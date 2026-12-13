#include <QApplication>
#include <QQmlEngine>
#include <QQmlComponent>
#include <QAction>
#include <QFile>
#include <QDir>
#include <cstdio>
#include <windows.h>
int main(int argc, char** argv) {
    qInstallMessageHandler([](QtMsgType,const QMessageLogContext&,const QString& s){
        fprintf(stderr,"%s\n",qPrintable(s)); fflush(stderr);
    });
    QApplication app(argc,argv);
    QQmlEngine engine;
    auto dir=QCoreApplication::applicationDirPath();
    engine.addImportPath(dir+"/qml");
    fprintf(stderr,"Qt %s, imports %s\n",qVersion(),qPrintable(engine.importPathList().join(",")));
    QQmlComponent test(&engine);
    test.setData("import QtQuick\nimport Together 1.0\nItem { TogetherBridge {id: bridge} property var handle: bridge.action }",QUrl::fromLocalFile(dir+"/probe.qml"));
    QScopedPointer<QObject> o(test.create());
    if (!o) {fprintf(stderr,"%s\n",qPrintable(test.errorString()));return 1;}
    auto* a=qobject_cast<QAction*>(o->property("handle").value<QObject*>());
    if (!a) {fprintf(stderr,"Action missing\n");return 2;}
    wchar_t path[32768]{};
    auto len=GetEnvironmentVariableW(L"VEYRA_XBOX_PLAYER_JS",path,32768);
    if (!len || len>=32768) {fprintf(stderr,"Player path missing\n");return 3;}
    QFile file(QString::fromWCharArray(path));
    if (!file.open(QIODevice::ReadOnly)) return 4;
    auto bytes=file.readAll();
    if (bytes.isEmpty() || bytes.contains("__VEYRA_SECRET__") || bytes.contains("__VEYRA_PORT__")) return 5;
    puts("QML action and Xbox player OK");
    return 0;
}
