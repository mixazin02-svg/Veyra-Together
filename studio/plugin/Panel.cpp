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
StateFn state = nullptr;
std::wstring localPage;
bool initialize() {
    // The Go runtime must stay loaded for the entire process lifetime.
    auto* dll = new QLibrary(QCoreApplication::applicationDirPath() + QStringLiteral("/VeyraLink.dll"), qApp);
    dll->setLoadHints(QLibrary::PreventUnloadHint);
    const auto start = reinterpret_cast<StartFn>(dll->resolve("VeyraStart"));
    state = reinterpret_cast<StateFn>(dll->resolve("VeyraPanel"));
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
        label->setText(QStringLiteral("Не удалось открыть панель. Проверь Microsoft Edge WebView2 и перезапусти Veyra."));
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
        resize(1100, 770);
        setMinimumSize(580,510);
    }
    void selectPage(const QString& mode) { pending = mode; route(); }
    void begin() {
        state(1);
        const auto dir = QStandardPaths::writableLocation(QStandardPaths::AppLocalDataLocation)
            + QStringLiteral("/share-webview");
        const auto path = QDir::toNativeSeparators(dir).toStdWString();
        if (!QDir().mkpath(dir)) return fail();
        auto done = Callback<ICoreWebView2CreateCoreWebView2EnvironmentCompletedHandler>(
            [self=QPointer<Panel>(this)](HRESULT hr, ICoreWebView2Environment* env)->HRESULT {
                if (!self || self->stopped) return S_OK;
                if (FAILED(hr) || !env) { self->fail(); return S_OK; }
                auto ready = Callback<ICoreWebView2CreateCoreWebView2ControllerCompletedHandler>(
                    [self](HRESULT res, ICoreWebView2Controller* c)->HRESULT {
                        if (!self || self->stopped) { if (c) c->Close(); return S_OK; }
                        if (FAILED(res) || !c) self->fail(); else self->attach(c);
                        return S_OK;
                    });
                if (FAILED(env->CreateCoreWebView2Controller(reinterpret_cast<HWND>(self->winId()),ready.Get())))
                    self->fail();
                return S_OK;
            });
        if (FAILED(CreateCoreWebView2EnvironmentWithOptions(nullptr,path.c_str(),nullptr,done.Get()))) fail();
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
