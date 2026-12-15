// SPDX-License-Identifier: GPL-3.0-only
// 10.5: Together lives in Veyra's own Qt screens (TogetherHome.qml). The
// WebView2 panel is gone: this file only loads VeyraLink.dll and passes the
// screens' JSON commands to it. No browser runtime is created by Together.
#include "Panel.hpp"
#include "Connect.hpp"
#include <QAction>
#include <QApplication>
#include <QLibrary>
#include <QMessageBox>
#include <string>

namespace veyra::link {
namespace {
using StartFn = int (*)(char*, int);
using StateFn = void (*)(int);
using GuestFn = int (*)(const char*, char*, int);
GuestFn guestFn = nullptr;
bool initialize() {
    // The Go runtime must stay loaded for the entire process lifetime.
    auto* dll = new QLibrary(QCoreApplication::applicationDirPath() + QStringLiteral("/VeyraLink.dll"), qApp);
    dll->setLoadHints(QLibrary::PreventUnloadHint);
    const auto start = reinterpret_cast<StartFn>(dll->resolve("VeyraStart"));
    const auto state = reinterpret_cast<StateFn>(dll->resolve("VeyraPanel"));
    guestFn = reinterpret_cast<GuestFn>(dll->resolve("VeyraGuest"));
    char data[256]{};
    if (!start || !state || !guestFn || start(data, static_cast<int>(sizeof data)) != 1) return false;
    const auto fields = QByteArray(data).split('\n');
    if (fields.size() != 3 || !fields[0].startsWith("http://127.0.0.1:") ||
        fields[1].toUShort() == 0 || fields[2].size() != 64) return false;
    // The port and key still serve Veyra's own Xbox V2 player (Plugin.cpp).
    port = fields[1].toStdString();
    playerKey = fields[2].toStdString();
    state(0);
    return true;
}
}
// 10.0: the Qt screens talk to VeyraLink directly.
QString guestCall(const QString& json) {
    if (!guestFn) return QStringLiteral("{\"phase\":\"unavailable\"}");
    QByteArray in = json.toUtf8();
    QByteArray out(65536, '\0');
    const int n = guestFn(in.constData(), out.data(), static_cast<int>(out.size()));
    return n > 0 ? QString::fromUtf8(out.constData(), n) : QStringLiteral("{}");
}
// The action marks Together as installed; Veyra's dock opens the Together
// screen on the home page itself (TopDock.qml, requestTogether).
QAction* createAction(QObject* parent) {
    auto* action = new QAction(parent);
    const bool ready = initialize();
    QObject::connect(action, &QAction::triggered, action, [ready] {
        if (!ready)
            QMessageBox::warning(nullptr, QStringLiteral("Veyra"), QStringLiteral("Не удалось загрузить VeyraLink.dll. Распакуйте сборку целиком."));
    });
    return action;
}
}
