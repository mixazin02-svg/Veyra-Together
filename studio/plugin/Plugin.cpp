// SPDX-License-Identifier: GPL-3.0-only
#include <QQmlExtensionPlugin>
#include <QQmlEngine>
#include <QQmlContext>
#include <QAction>
#include <QFile>
#include <QTemporaryFile>
#include <QDir>
#include <QCoreApplication>
#include <windows.h>
#include "Panel.hpp"
#include "Connect.hpp"

#include <QtQml/qqml.h>
class TogetherBridge : public QObject {
    Q_OBJECT
    Q_PROPERTY(QObject* action READ action CONSTANT)
    QAction* handle;
public:
    QObject* action() const { return handle; }
    TogetherBridge() : handle(veyra::link::createAction(this)) {
        if (veyra::link::playerKey.empty()) return;
        QFile in(QStringLiteral(":/studio/player.js"));
        if (!in.open(QIODevice::ReadOnly)) return;
        QByteArray bundle=in.readAll();
        bundle.replace("__VEYRA_PORT__",QByteArray::fromStdString(veyra::link::port));
        bundle.replace("__VEYRA_SECRET__",QByteArray::fromStdString(veyra::link::playerKey));
        auto* file = new QTemporaryFile(QDir::tempPath()+QStringLiteral("/Together-XXXXXX.js"),this);
        if (!file->open() || file->write(bundle)!=bundle.size() || !file->flush()) return;
        const auto path=QDir::toNativeSeparators(file->fileName()).toStdWString();
        file->close();
        SetEnvironmentVariableW(L"VEYRA_XBOX_PLAYER_JS",path.c_str());
    }
};
class TogetherPlugin final : public QQmlExtensionPlugin {
    Q_OBJECT
    Q_PLUGIN_METADATA(IID QQmlExtensionInterface_iid)
public:
    void registerTypes(const char* uri) override {
        qmlRegisterType<TogetherBridge>(uri,1,0,"TogetherBridge");
    }
};
#include "Plugin.moc"
