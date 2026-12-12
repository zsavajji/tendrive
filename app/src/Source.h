#ifndef SOURCE_H
#define SOURCE_H

#include <bb/system/InvokeRequest>
#include <QObject>
#include <QProcess>
#include <QSettings>
#include <QStringList>
#include <QTimer>
#include <QVariantList>

class EngineLink;

// The File Manager sources, registered as root as scripts/gate-register.sh does, the boot timer, and
// "free up space". Everything that runs as root is built here, from names and a secret that were
// checked first, and runs through QProcess: the UI thread never waits for it.
class Source : public QObject
{
    Q_OBJECT
    // The master switch ("Enabled": Tendrive on or off), kept in settings.ini.
    Q_PROPERTY(bool master READ master NOTIFY masterChanged)
    // "Start at boot" (the engine's boot timer), kept in settings.ini as `boot`; its own setting.
    Q_PROPERTY(bool bootStart READ bootStart NOTIFY bootStartChanged)
    Q_PROPERTY(bool rootAvailable READ rootAvailable CONSTANT)
    Q_PROPERTY(bool busy READ busy NOTIFY busyChanged)
public:
    explicit Source(EngineLink *link, QObject *parent = 0);

    bool master() const { return m_master; }
    bool bootStart() const { return m_boot; }
    bool rootAvailable() const { return !m_helper.isEmpty(); }
    bool busy() const { return m_stage != Idle; }

    // The master switch: kept, told to the engine (master.apply), the boot timer follows it, and a sync.
    Q_INVOKABLE void setMaster(bool on);
    // "Start at boot": kept, and the boot timer registered or removed (only while the master switch is on).
    Q_INVOKABLE void setBootStart(bool on);
    // The accounts as the engine gave them ([{name, port, enabled, ...}]) and the WebDAV secret: syncs
    // when the set of enabled accounts changed while the master switch is on (and once per run, which
    // puts the sources back after a reboot).
    Q_INVOKABLE void update(const QVariantList &remotes, const QString &secret);
    // Removes the cache folders of our accounts in todtm's data, when todtm is not running.
    Q_INVOKABLE void freeSpace();
    // The same for one account (no default argument: QML in Qt 4.8 does not take them).
    Q_INVOKABLE void freeAccountSpace(const QString &name);
    // Stops todtm (SIGTERM, waits 10 s) and then clears the caches of these accounts; offered by stopOffered.
    Q_INVOKABLE void stopAndFree(const QStringList &names);
    // Stops todtm (SIGTERM, waits 10 s), nothing else; offered by restartOffered.
    Q_INVOKABLE void restartTodtm();
    // Asks how much the File Manager's cache of one account holds: the answer is cacheMeasured, with no toast.
    Q_INVOKABLE void measureCache(const QString &name);
    // Hands an http(s) address to the phone's browser.
    Q_INVOKABLE void openBrowser(const QString &url);
    // Asks which apps open an http(s) address; the answer is browsersFound. For a sign-in (withSystem false) the
    // phone's own Browser is left out when another app can open it; a plain link (withSystem true) keeps it.
    Q_INVOKABLE void findBrowsers(const QString &url, bool withSystem = false);
    // Hands an http(s) address to the given target (a browsersFound key) and remembers the choice.
    Q_INVOKABLE void openWith(const QString &target, const QString &url);
    // The target last given to openWith, or an empty string.
    Q_INVOKABLE QString lastBrowser() const;

signals:
    void masterChanged();
    void bootStartChanged();
    void busyChanged();
    // What the user should read after a sync or a free-up, in the phone's language.
    void outcome(QString text);
    // The answer to findBrowsers: [{key, label}], empty on error, and the address asked about.
    void browsersFound(QVariantList targets, QString url);
    // The answer to measureCache, and after a clear: the cache of that account in bytes; -1 when it could
    // not be measured.
    void cacheMeasured(QString name, double bytes);
    // The third refusal in a row because todtm runs: the UI may offer stopAndFree(names).
    void stopOffered(QStringList names);
    // A sync added or removed sources (these names) while todtm runs: the UI may offer restartTodtm().
    void restartOffered(QStringList changed);
    // The Hub notification of an offline folder's conflicts was tapped.
    void conflictsInvoked(QString name, QString path);

private slots:
    void invoked(const bb::system::InvokeRequest &request);
    void processFinished();
    void processError(QProcess::ProcessError error);
    void rootTimedOut();
    void bootTimerReplied();
    void browsersReplied();

private:
    enum Stage { Idle, Reading, Writing, Freeing, Measuring };
    struct Entry { QString name; int port; };

    enum BootStep { BootRegister, BootDeregisterFirst, BootRegisterAgain, BootDeregister };
    void applyBootTimer(bool on);
    void sendBootTimer(BootStep step);
    void invokeOpen(const QString &target, const QString &url);
    void maybeSync(bool forced);
    void startRoot(Stage stage, const QString &script, const QString &list);
    void readFinished(const QString &text);
    void writeFinished(const QString &text);
    void freeFinished(const QString &text);
    void measureFinished(const QString &text);
    void startFree(const QStringList &names);
    void finish(const QString &message);
    void setStage(Stage stage);

    QSettings m_file;
    EngineLink *m_link;
    QProcess m_process;
    QTimer m_watchdog;       // a root helper that hangs is killed, so busy never stays set
    QString m_helper;
    bool m_master;
    bool m_boot;
    bool m_checked;      // a sync has been looked at in this run
    bool m_again;        // a change came while a sync ran
    bool m_warnedRoot;
    int m_refusals;      // clears refused in a row because todtm runs; 0 after a clear that ran
    bool m_stopping;     // the Freeing stage in flight is a stopAndFree or a restartTodtm
    bool m_restarting;   // ... a restartTodtm: no clear
    Stage m_stage;
    QString m_secret;
    QList<Entry> m_enabled;  // enabled accounts, from the last update()
    QStringList m_allNames;  // every account's name
    // The sync in flight.
    QList<Entry> m_wanted;
    QStringList m_previous;
    QStringList m_taken;     // wanted names that belong to something else on the phone: left alone
    QStringList m_others;    // other apps' entries of the servers list, as they were (compact JSON)
    QString m_signature;
    QString m_target;        // the account being measured
    QStringList m_freeNames; // the accounts the clear in flight is for
};

#endif
