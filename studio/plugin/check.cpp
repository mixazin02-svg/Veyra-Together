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
    const bool missing=argc>1 && QByteArray(argv[1])=="--missing";
    QQmlComponent test(&engine);
    test.loadFromModule("Veyra","Main");
    if (!test.isReady()) {fprintf(stderr,"%s\n",qPrintable(test.errorString()));return 1;}
    // Main depends on the native video bridge for data bindings. The smoke
    // test leaves those unset and checks the real root and Together action.
    qInstallMessageHandler([](QtMsgType,const QMessageLogContext&,const QString& s){
        if (s.contains("Studio") || s.contains("Together") || s.contains("not installed"))
            fprintf(stderr,"%s\n",qPrintable(s.left(350)));
    });
    QScopedPointer<QObject> o(test.create());
    if (!o) {fprintf(stderr,"%s\n",qPrintable(test.errorString()));return 2;}
    for(int i=0;i<4;i++) app.processEvents();
    auto* a=qobject_cast<QAction*>(o->property("studioAction").value<QObject*>());
    if (missing) {
        if (a) return 6;
        puts("Main.qml created without Together");
        return 0;
    }
    if (!a) {fprintf(stderr,"Action missing\n");return 7;}
    puts("Main.qml and Together created");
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
