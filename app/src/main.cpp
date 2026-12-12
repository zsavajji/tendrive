#include <bb/ApplicationInfo>
#include <bb/cascades/AbstractPane>
#include <bb/cascades/Application>
#include <bb/cascades/QmlDocument>
#include <bb/system/ApplicationStartupMode>
#include <bb/system/LocaleHandler>
#include <QCoreApplication>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QSettings>
#include <QTextCodec>
#include <QTranslator>
#include <QtDeclarative>
#include <cstdio>
#include <sys/time.h>
#include <time.h>
#include <unistd.h>

#include "EngineLink.h"
#include "MemoryPatch.h"
#include "Share.h"
#include "Source.h"

using namespace bb::cascades;

// qDebug and qWarning, QML's errors included, go nowhere on the phone by themselves: they go to
// data/logs/ui.log, which outlives the process. Never log a secret (the engine's token, the WebDAV
// secret, a password).
static FILE *logFile = 0;

static void writeLog(QtMsgType, const char *msg)
{
    if (!logFile)
        return;
    timeval now;
    gettimeofday(&now, 0);
    tm local;
    localtime_r(&now.tv_sec, &local);
    char stamp[32];
    strftime(stamp, sizeof stamp, "%b %d %H:%M:%S", &local);
    fprintf(logFile, "%s.%03d %s\n", stamp, int(now.tv_usec / 1000), msg);
    fflush(logFile); // with the OS at once: a kill keeps every line before it
}

static void startLog()
{
    const QString path = QDir::homePath() + "/logs/ui.log";
    QDir().mkpath(QFileInfo(path).path());
    if (QFileInfo(path).size() > 256 * 1024) {
        QFile::remove(path + ".1");
        QFile::rename(path, path + ".1");
    }
    logFile = fopen(QFile::encodeName(path).constData(), "a");
    qInstallMsgHandler(writeLog);
    qDebug("UI started, pid %d", int(getpid()));
}

// A QML error otherwise quits the app at start with nothing to show; a page's error shows only as a
// page that never opens.
static bool loaded(QmlDocument *document, const char *name)
{
    if (!document->hasErrors())
        return true;
    foreach (const QDeclarativeError &error, document->errors())
        qWarning("QML %s: %s", name, qPrintable(error.toString()));
    return false;
}

// With a file data/check-qml, every document of the app is compiled at start and the result logged.
static void checkDocuments()
{
    if (!QFile::exists(QDir::homePath() + "/check-qml"))
        return;
    const QDir assets(QDir::currentPath() + "/app/native/assets");
    foreach (const QString &file, assets.entryList(QStringList() << "*.qml", QDir::Files)) {
        QmlDocument *document = QmlDocument::create("asset:///" + file);
        qDebug("check-qml: %s %s", qPrintable(file), document->hasErrors() ? "FAILED" : "ok");
        loaded(document, qPrintable(file));
        delete document;
    }
}

Q_DECL_EXPORT int main(int argc, char **argv)
{
    Application app(argc, argv);
    startLog();
    // Leftovers of the sign-in WebView of earlier builds (the page has none now): cookies and a page-icon cache.
    static const char *const webviewFiles[] = { "cookieCollection.db", "cookieCollection.db-wal", "cookieCollection.db-shm", "hsts.db", "WebpageIcons.db" };
    for (unsigned i = 0; i < sizeof webviewFiles / sizeof webviewFiles[0]; ++i)
        QFile::remove(QDir::homePath() + "/" + webviewFiles[i]);
    // The sources are UTF-8; Qt 4 reads tr() and C-string literals as Latin-1 unless told.
    QTextCodec::setCodecForTr(QTextCodec::codecForName("UTF-8"));
    QTextCodec::setCodecForCStrings(QTextCodec::codecForName("UTF-8"));
    // The phone's language, once at start. Not applicationDirPath(): that is the launcher's /bin; the
    // bar's folder is app/native under the working directory. English, the source text, has a file only for its plurals.
    QTranslator translator;
    const QString language = bb::system::LocaleHandler(bb::system::LocaleType::Messages).locale().name().section('_', 0, 0);
    if (translator.load("tendrive_" + language, QDir::currentPath() + "/app/native/assets/translations"))
        app.installTranslator(&translator);

    EngineLink link(&app);
    const bool asCard = link.invoker()->startupMode() == bb::system::ApplicationStartupMode::InvokeCard;
    // The swipe-down menu is main.qml's Menu.definition (Settings, About); the Share card has none.
    app.setMenuEnabled(!asCard);
    // The root context, not the document's: every page made later descends from it.
    QDeclarativeContext *shared = QmlDocument::defaultDeclarativeEngine()->rootContext();
    shared->setContextProperty("link", &link);
    shared->setContextProperty("uiLanguage", language); // services.js picks the guide's language from it
    QObject::connect(&app, SIGNAL(fullscreen()), &link, SLOT(resume()));

    Source *source = 0;
    Share *share = 0;
    if (asCard) {
        share = new Share(link.invoker(), &app);
        shared->setContextProperty("share", share);
        // The app's "Enabled" switch (settings.ini, Source's), read once: the card is short-lived.
        shared->setContextProperty("tendriveOn", QSettings(QDir::homePath() + "/settings.ini", QSettings::IniFormat).value("master", false));
    } else {
        // The engine posts the Hub notification of an offline folder's conflicts and has no translations:
        // the text in the phone's language goes to it in a file (the engine reads it at each post).
        QFile note(QDir::homePath() + "/conflict-note.txt");
        if (note.open(QIODevice::WriteOnly | QIODevice::Truncate)) {
            note.write((QCoreApplication::translate("main", "Conflicts") + "\n"
                        + QCoreApplication::translate("main", "%1: some files changed both on the phone and in the cloud. Resolve now?")
                        + "\n").toUtf8());
        }
        source = new Source(&link, &app);
        shared->setContextProperty("source", source);
        shared->setContextProperty("memoryPatch", new MemoryPatch(&app));
        shared->setContextProperty("appVersion", bb::ApplicationInfo().version());
    }
    qDebug("started as a %s", asCard ? "card" : "app");

    QmlDocument *document = QmlDocument::create(asCard ? "asset:///SharePage.qml" : "asset:///main.qml").parent(&app);
    if (!loaded(document, asCard ? "SharePage.qml" : "main.qml"))
        return 1;
    AbstractPane *root = document->createRootObject<AbstractPane>();
    if (!root) {
        qWarning("QML: no root object");
        return 1;
    }
    // setScene() deletes a replaced scene the Application owns, and it owns one that came without a parent.
    root->setParent(document);
    app.setScene(root);
    checkDocuments();
    link.start(); // last, after the scene is set
    const int rc = Application::exec();
    app.setScene(0);
    return rc;
}
