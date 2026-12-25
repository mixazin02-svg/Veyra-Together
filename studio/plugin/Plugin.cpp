// SPDX-License-Identifier: GPL-3.0-only
#include <QQmlExtensionPlugin>
#include <QQmlEngine>
#include <QQmlContext>
#include <QAction>
#include <QFile>
#include <QSaveFile>
#include <QTemporaryFile>
#include <QDir>
#include <QCoreApplication>
#include <QFileSystemWatcher>
#include <QJsonDocument>
#include <QJsonObject>
#include <QRegularExpression>
#include <QProcess>
#include <QTimer>
#include <QFileInfo>
#include <windows.h>
#include "Panel.hpp"
#include "Connect.hpp"
#include "Dots.hpp"

#include <QtQml/qqml.h>
class TogetherBridge : public QObject {
    Q_OBJECT
    Q_PROPERTY(QObject* action READ action CONSTANT)
    // 9.3.2: the Together panel's look, written by VeyraLink to view.json
    Q_PROPERTY(QString accent READ accent NOTIFY viewChanged)
    Q_PROPERTY(bool light READ light NOTIFY viewChanged)
    Q_PROPERTY(QString lang READ lang NOTIFY viewChanged)
    QAction* handle;
    QFileSystemWatcher watcher;
    QString accentValue{QStringLiteral("#9af4c0")}, langValue{QStringLiteral("ru")};
    bool lightValue=false;
    QString viewDir() const { return qEnvironmentVariable("LOCALAPPDATA")+QStringLiteral("/VeyraTogether"); }
    void readView() {
        QFile f(viewDir()+QStringLiteral("/view.json"));
        if (!f.open(QIODevice::ReadOnly)) return;
        const auto o=QJsonDocument::fromJson(f.read(4096)).object();
        const auto color=o.value(QStringLiteral("color")).toString();
        const QString accent=QRegularExpression(QStringLiteral("^[0-9a-f]{6}$")).match(color).hasMatch() ? QStringLiteral("#")+color : accentValue;
        const bool light=o.value(QStringLiteral("theme")).toString()==QStringLiteral("light");
        const QString lang=o.value(QStringLiteral("lang")).toString()==QStringLiteral("en") ? QStringLiteral("en") : QStringLiteral("ru");
        if (accent==accentValue && light==lightValue && lang==langValue) return;
        accentValue=accent; lightValue=light; langValue=lang;
        emit viewChanged();
    }
    void watchView() {
        QDir().mkpath(viewDir());
        if (!watcher.directories().contains(viewDir())) watcher.addPath(viewDir());
        const QString file=viewDir()+QStringLiteral("/view.json");
        if (QFile::exists(file) && !watcher.files().contains(file)) watcher.addPath(file);
    }
signals:
    void viewChanged();
public:
    QObject* action() const { return handle; }
    QString accent() const { return accentValue; }
    bool light() const { return lightValue; }
    QString lang() const { return langValue; }
    // 10.0 native guest: JSON command in, state out (see guest.go).
    Q_INVOKABLE QString uiBackend() const {
        QFile f(viewDir()+QStringLiteral("/ui-backend.txt"));
        if (f.open(QIODevice::ReadOnly)) {
            const QString v=QString::fromLatin1(f.read(16)).trimmed();
            if (v==QStringLiteral("software") || v==QStringLiteral("d3d12")) return v;
        }
        return QStringLiteral("d3d11");
    }
    Q_INVOKABLE bool saveUiBackend(const QString &mode) {
        if (mode!=QStringLiteral("software") && mode!=QStringLiteral("d3d11") && mode!=QStringLiteral("d3d12")) return false;
        if (!QDir().mkpath(viewDir())) return false;
        QSaveFile f(viewDir()+QStringLiteral("/ui-backend.txt"));
        const QByteArray bytes=mode.toLatin1();
        return f.open(QIODevice::WriteOnly) && f.write(bytes)==bytes.size() && f.commit();
    }
    Q_INVOKABLE QString guest(const QString& json) { return veyra::link::guestCall(json); }
    // 10.2: restart Veyra after a one-click update. 16.3: Veyra.exe itself waits
    // until this process is gone (StartTogether.cpp). Before, it was started two
    // seconds later; closing takes three and more, so two Veyras lived at once.
    Q_INVOKABLE bool restart() {
        const QString exe=QDir::cleanPath(QCoreApplication::applicationDirPath()+QStringLiteral("/../Veyra.exe"));
        if (!QFileInfo(exe).isFile()) return false;
        QProcess p;
        p.setProgram(exe);
        p.setArguments({QStringLiteral("--after"),QString::number(QCoreApplication::applicationPid())});
        p.setWorkingDirectory(QFileInfo(exe).absolutePath());
        if (!p.startDetached()) return false;
        QTimer::singleShot(250,qApp,&QCoreApplication::quit);
        return true;
    }
    TogetherBridge() : handle(veyra::link::createAction(this)) {
        // The bridge renames view.json into place: watch the folder and the file.
        connect(&watcher,&QFileSystemWatcher::directoryChanged,this,[this]{ watchView(); readView(); });
        connect(&watcher,&QFileSystemWatcher::fileChanged,this,[this]{ watchView(); readView(); });
        watchView();
        readView();
        if (veyra::link::playerKey.empty()) return;
        QFile in(QStringLiteral(":/studio/player.js"));
        if (!in.open(QIODevice::ReadOnly)) return;
        QByteArray bundle=in.readAll();
        wchar_t eco[2]{};
        if (GetEnvironmentVariableW(L"VEYRA_TOGETHER_ECO",eco,2)==1 && eco[0]==L'1')
            bundle.replace("e.videoBitrate&&h.setVideoBitrate(e.videoBitrate)",
                "e.controlOnly===true?h.setVideoBitrate(Math.min(1500,e.videoBitrate>0?e.videoBitrate:1500)):e.videoBitrate&&h.setVideoBitrate(e.videoBitrate)");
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
        registerDots(uri); // 18.0
    }
};
#include "Plugin.moc"
