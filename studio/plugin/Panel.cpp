// SPDX-License-Identifier: GPL-3.0-only
// One non-modal tool inside Veyra. The game HWND remains separate from the
// invitation, TURN settings and preview. No Electron runtime is launched.
#include "Panel.hpp"
#include "Connect.hpp"
#include <QAction>
#include <QApplication>
#include <QCloseEvent>
#include <QDir>
#include <QLabel>
#include <QFile>
#include <QFileInfo>
#include <QLibrary>
#include <QMessageBox>
#include <QPointer>
#include <QStandardPaths>
#include <QWidget>
#include <windows.h>
#include <wrl.h>
#include <WebView2.h>
#include <string>
using Microsoft::WRL::Callback;
using Microsoft::WRL::ComPtr;

namespace veyra::link {
namespace {
using StartFn = int (*)(char*, int);
using StateFn = void (*)(int);
using GuestFn = int (*)(const char*, char*, int);
StateFn state = nullptr;
GuestFn guestFn = nullptr;
std::wstring localPage;
QString runtimePath() {
    return QDir::cleanPath(QCoreApplication::applicationDirPath()+QStringLiteral("/../WebView2"));
}
void runtimeStatus(const QString& message) {
    QDir logs(QCoreApplication::applicationDirPath()+QStringLiteral("/../logs"));
    if (!logs.mkpath(QStringLiteral("."))) return;
    QFile file(logs.filePath(QStringLiteral("together-webview.log")));
    if (file.open(QIODevice::WriteOnly | QIODevice::Append)) file.write(message.toUtf8()+"\n");
}
void reportBrowser(ICoreWebView2 *view) {
    UINT32 pid = 0;
    if (FAILED(view->get_BrowserProcessId(&pid))) return;
    HANDLE h=OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION,FALSE,pid);
    if (!h) return;
    wchar_t image[32768];
    DWORD length=32768;
    const bool found=QueryFullProcessImageNameW(h,0,image,&length);
    CloseHandle(h);
    if (!found) return;
    const QFileInfo actual(QString::fromWCharArray(image,length));
    const QFileInfo bundled(runtimePath()+QStringLiteral("/msedgewebview2.exe"));
    runtimeStatus(actual==bundled ? QStringLiteral("page-loaded bundled") : QStringLiteral("page-loaded system"));
}
bool initialize() {
    runtimeStatus(QStringLiteral("initialize"));
    // The Go runtime must stay loaded for the entire process lifetime.
    auto* dll = new QLibrary(QCoreApplication::applicationDirPath() + QStringLiteral("/VeyraLink.dll"), qApp);
    dll->setLoadHints(QLibrary::PreventUnloadHint);
    const auto start = reinterpret_cast<StartFn>(dll->resolve("VeyraStart"));
    state = reinterpret_cast<StateFn>(dll->resolve("VeyraPanel"));
    guestFn = reinterpret_cast<GuestFn>(dll->resolve("VeyraGuest"));
    char data[256]{};
    if (!start || !state || start(data, static_cast<int>(sizeof data)) != 1) return false;
    const auto fields = QByteArray(data).split('\n');
    if (fields.size() != 3 || !fields[0].startsWith("http://127.0.0.1:") ||
        fields[1].toUShort() == 0 || fields[2].size() != 64) return false;
    localPage = QString::fromLatin1(fields[0]).toStdWString();
    port = fields[1].toStdString();
    playerKey = fields[2].toStdString();
    state(0);
    return true;
}

class Panel final : public QWidget {
    ComPtr<ICoreWebView2Controller> controller;
    ComPtr<ICoreWebView2> view;
    QLabel* label;
    bool stopped = false;
    bool loaded = false;
    QString pending;
    void route() {
        if (!loaded || !view || stopped || pending.isEmpty()) return;
        // Only three fixed commands, and never switch roles mid-session.
        const wchar_t* command = pending == QStringLiteral("join")
            ? LR"js(if (!document.querySelector('#setup').hidden) { document.querySelector('#friend').click(); document.querySelector('#code').focus() })js"
            : pending == QStringLiteral("pad")
            ? LR"js(if (!document.querySelector('#setup').hidden && !document.querySelector('#padDialog').open) document.querySelector('#padOpen').click())js"
            : LR"js(if (!document.querySelector('#setup').hidden) document.querySelector('#owner').click())js";
        pending.clear();
        view->ExecuteScript(command, nullptr);
    }
    void fail() {
        shutdown();
        label->setText(QFileInfo::exists(runtimePath()+QStringLiteral("/msedgewebview2.exe"))
            ? QStringLiteral("Не удалось открыть панель. Проверь папку WebView2 рядом с Veyra.exe и журнал logs/together-webview.log.")
            : QStringLiteral("Не удалось открыть панель через системный WebView2. Обнови его с сайта Microsoft "
                             "(<a href=\"https://go.microsoft.com/fwlink/p/?LinkId=2124703\">установщик WebView2 Runtime</a>) "
                             "и перезапусти Veyra. Подробности в logs/together-webview.log."));
        label->show();
    }
    // 9.3.1: the portable ZIP no longer bundles WebView2; Windows provides the Evergreen runtime.
    void missingRuntime() {
        shutdown();
        label->setText(QStringLiteral("Для панели Together и плеера Xbox V2 нужен Microsoft WebView2 Runtime. "
                                      "В Windows 11 он уже есть, в Windows 10 обычно ставится вместе с Edge.<br><br>"
                                      "<a href=\"https://go.microsoft.com/fwlink/p/?LinkId=2124703\">Скачать установщик WebView2 Runtime</a> "
                                      "(Microsoft, около 2 МБ), установить и перезапустить Veyra."));
        label->show();
    }
    void bounds() {
        if (!controller) return;
        RECT rect{};
        if (GetClientRect(reinterpret_cast<HWND>(winId()), &rect)) controller->put_Bounds(rect);
    }
    void attach(ICoreWebView2Controller* created) {
        controller = created;
        if (FAILED(controller->get_CoreWebView2(&view)) || !view) return fail();
        ComPtr<ICoreWebView2Settings> settings;
        if (SUCCEEDED(view->get_Settings(&settings)) && settings) {
            settings->put_AreDevToolsEnabled(FALSE);
            settings->put_AreDefaultContextMenusEnabled(FALSE);
            settings->put_IsStatusBarEnabled(FALSE);
        }
        EventRegistrationToken t{};
        if (FAILED(view->add_NavigationStarting(Callback<ICoreWebView2NavigationStartingEventHandler>(
            [](ICoreWebView2*, ICoreWebView2NavigationStartingEventArgs* args)->HRESULT {
                LPWSTR uri = nullptr;
                const bool valid = SUCCEEDED(args->get_Uri(&uri)) && uri &&
                    (localPage == uri || localPage.substr(0, localPage.find(L'#')) == uri);
                CoTaskMemFree(uri);
                return args->put_Cancel(!valid);
            }).Get(), &t))) return fail();
        if (FAILED(view->add_NewWindowRequested(Callback<ICoreWebView2NewWindowRequestedEventHandler>(
            [](ICoreWebView2*, ICoreWebView2NewWindowRequestedEventArgs* args)->HRESULT {
                return args->put_Handled(TRUE);
            }).Get(), &t))) return fail();
        view->add_ContainsFullScreenElementChanged(Callback<ICoreWebView2ContainsFullScreenElementChangedEventHandler>(
            [self=QPointer<Panel>(this)](ICoreWebView2* sender, IUnknown*)->HRESULT {
                BOOL full = FALSE;
                if (self && !self->stopped && SUCCEEDED(sender->get_ContainsFullScreenElement(&full))) {
                    if (full) self->showFullScreen(); else self->showNormal();
                }
                return S_OK;
            }).Get(), &t);
        bounds();
        label->hide();
        controller->put_IsVisible(TRUE);
        if (FAILED(view->add_NavigationCompleted(Callback<ICoreWebView2NavigationCompletedEventHandler>(
            [self=QPointer<Panel>(this)](ICoreWebView2*, ICoreWebView2NavigationCompletedEventArgs* args)->HRESULT {
                BOOL success = FALSE;
                if (self && !self->stopped && SUCCEEDED(args->get_IsSuccess(&success)) && success) {
                    reportBrowser(self->view.Get());
                    self->loaded = true;
                    self->route();
                }
                return S_OK;
            }).Get(), &t))) return fail();
        if (FAILED(view->Navigate(localPage.c_str()))) fail();
    }
protected:
    void resizeEvent(QResizeEvent*) override { label->setGeometry(rect()); bounds(); }
    void moveEvent(QMoveEvent*) override { if (controller) controller->NotifyParentWindowPositionChanged(); }
    void closeEvent(QCloseEvent* event) override { shutdown(); event->accept(); }
public:
    Panel() : label(new QLabel(QStringLiteral("Подключаем модуль совместной игры…"), this)) {
        setWindowTitle(QStringLiteral("Veyra · Совместная игра"));
        setAttribute(Qt::WA_QuitOnClose, false);
        setObjectName(QStringLiteral("VeyraShare"));
        setStyleSheet(QStringLiteral("#VeyraShare {background:#101115} QLabel {color:#eeeeef}"));
        label->setAlignment(Qt::AlignCenter);
        label->setWordWrap(true);
        label->setTextFormat(Qt::RichText);
        label->setOpenExternalLinks(true);
        label->setContentsMargins(40, 0, 40, 0);
        resize(1100, 770);
        setMinimumSize(580,510);
    }
    void selectPage(const QString& mode) { pending = mode; route(); }
    void begin() {
        state(1);
        runtimeStatus(QStringLiteral("panel-start"));
        const auto runtime = QDir::toNativeSeparators(runtimePath()).toStdWString();
        const bool fixed = QFileInfo::exists(runtimePath()+QStringLiteral("/msedgewebview2.exe"));
        const auto dir = QStandardPaths::writableLocation(QStandardPaths::AppLocalDataLocation)
            + QStringLiteral("/share-webview");
        const auto path = QDir::toNativeSeparators(dir).toStdWString();
        if (!QDir().mkpath(dir)) return fail();
        if (!fixed) {
            LPWSTR version = nullptr;
            const auto found = GetAvailableCoreWebView2BrowserVersionString(nullptr, &version);
            runtimeStatus(SUCCEEDED(found) && version
                ? QStringLiteral("system runtime %1").arg(QString::fromWCharArray(version))
                : QStringLiteral("system runtime missing %1").arg(quint32(found),0,16));
            const bool present = SUCCEEDED(found) && version;
            if (version) CoTaskMemFree(version);
            if (!present) return missingRuntime();
        }
        auto done = Callback<ICoreWebView2CreateCoreWebView2EnvironmentCompletedHandler>(
            [self=QPointer<Panel>(this)](HRESULT hr, ICoreWebView2Environment* env)->HRESULT {
                if (!self || self->stopped) return S_OK;
                if (FAILED(hr) || !env) { runtimeStatus(QStringLiteral("environment %1").arg(quint32(hr),0,16)); self->fail(); return S_OK; }
                auto ready = Callback<ICoreWebView2CreateCoreWebView2ControllerCompletedHandler>(
                    [self](HRESULT res, ICoreWebView2Controller* c)->HRESULT {
                        if (!self || self->stopped) { if (c) c->Close(); return S_OK; }
                        if (FAILED(res) || !c) { runtimeStatus(QStringLiteral("controller %1").arg(quint32(res),0,16)); self->fail(); } else self->attach(c);
                        return S_OK;
                    });
                if (FAILED(env->CreateCoreWebView2Controller(reinterpret_cast<HWND>(self->winId()),ready.Get())))
                    self->fail();
                return S_OK;
            });
        const auto hr=CreateCoreWebView2EnvironmentWithOptions(fixed ? runtime.c_str() : nullptr,path.c_str(),nullptr,done.Get());
        if (FAILED(hr)) {
            runtimeStatus(QStringLiteral("create %1").arg(quint32(hr),0,16));
            fail();
        }
    }
    void shutdown() {
        if (stopped) return;
        stopped = true;
        state(0);
        if (controller) controller->Close();
        view.Reset();
        controller.Reset();
    }
    ~Panel() override { shutdown(); }
};
QPointer<Panel> panel;
}
// 10.0: the native guest screen talks to VeyraLink directly, without WebView2.
QString guestCall(const QString& json) {
    if (!guestFn) return QStringLiteral("{\"phase\":\"unavailable\"}");
    QByteArray in = json.toUtf8();
    QByteArray out(65536, '\0');
    const int n = guestFn(in.constData(), out.data(), static_cast<int>(out.size()));
    return n > 0 ? QString::fromUtf8(out.constData(), n) : QStringLiteral("{}");
}
QAction* createAction(QObject* parent) {
    auto* action = new QAction(parent);
    const bool ready = initialize();
    QObject::connect(action, &QAction::triggered, action, [ready,action] {
        if (!ready) {
            QMessageBox::warning(nullptr,QStringLiteral("Veyra"),QStringLiteral("Не удалось загрузить VeyraLink.dll. Распакуй сборку целиком."));
            return;
        }
        if (panel && !panel->isVisible()) { delete panel.data(); }
        if (!panel) {
            panel = new Panel;
            panel->show();
            panel->begin();
        }
        panel->selectPage(action->text());
        if (panel->isMinimized()) panel->showNormal();
        panel->raise();
        panel->activateWindow();
    });
    QObject::connect(qApp, &QCoreApplication::aboutToQuit, action, [] { delete panel.data(); });
    return action;
}
}
