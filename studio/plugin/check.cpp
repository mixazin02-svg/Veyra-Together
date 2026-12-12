#include <QApplication>
#include <QQmlEngine>
#include <QQmlComponent>
#include <QQmlContext>
#include <QAction>
#include <QFile>
#include <QDebug>
int main(int argc, char** argv) {
    QApplication app(argc,argv);
    QQmlEngine engine;
    engine.addImportPath(QCoreApplication::applicationDirPath()+"/qml");
    QQmlComponent test(&engine);
    test.setData("import QtQuick\nimport Together 1.0\nItem {property bool loaded: typeof vyTogether !== 'undefined'}",QUrl());
    QScopedPointer<QObject> o(test.create());
    if (!o || !o->property("loaded").toBool()) {qWarning()<<test.errors();return 1;}
    if (!QFile::exists(qEnvironmentVariable("VEYRA_XBOX_PLAYER_JS"))) return 2;
    return 0;
}
