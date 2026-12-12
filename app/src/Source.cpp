#include "Source.h"

#include "EngineLink.h"

#include <bb/data/JsonDataAccess>
#include <bb/system/InvokeAction>
#include <bb/system/InvokeDateTime>
#include <bb/system/InvokeRecurrenceRule>
#include <bb/system/InvokeQueryTargetsReply>
#include <bb/system/InvokeQueryTargetsRequest>
#include <bb/system/InvokeRecurrenceRuleFrequency>
#include <bb/system/InvokeReply>
#include <bb/system/InvokeReplyError>
#include <bb/system/InvokeRequest>
#include <bb/system/InvokeTarget>
#include <bb/system/InvokeTargetReply>
#include <bb/system/InvokeTimerRequest>
#include <QDate>
#include <QDir>
#include <QFile>
#include <QProcessEnvironment>
#include <QRegExp>
#include <QSet>
#include <QTime>
#include <QUrl>

#include <fcntl.h>
#include <unistd.h>

using namespace bb::data;

static const char *const kBootTimer = "tendrive-boot";
static const char *const kStatusMark = "@@TENDRIVE@@";

static bool validName(const QString &name)
{
    return QRegExp("[A-Za-z0-9][A-Za-z0-9_-]{0,31}").exactMatch(name);
}

static QString takenText(const QStringList &taken);

static bool validSecret(const QString &secret)
{
    return QRegExp("[0-9a-f]{32}").exactMatch(secret);
}

// The elements of a JSON array's text, each one compact (no white space outside strings, non-ASCII as
// \uXXXX: the text goes to the root shell in an environment variable, which Qt 4 encodes as Latin-1
// or the locale's). false when it is not an array.
static bool splitArray(const QString &text, QStringList *items)
{
    const QString t = text.trimmed();
    if (t.size() < 2 || t.at(0) != QLatin1Char('[') || t.at(t.size() - 1) != QLatin1Char(']'))
        return false;
    int depth = 0;
    bool inString = false, escaped = false;
    QString current;
    for (int i = 1; i < t.size() - 1; ++i) {
        const QChar c = t.at(i);
        if (inString) {
            if (c.unicode() > 127)
                current += QString("\\u%1").arg(c.unicode(), 4, 16, QLatin1Char('0'));
            else
                current += c;
            if (escaped)
                escaped = false;
            else if (c == QLatin1Char('\\'))
                escaped = true;
            else if (c == QLatin1Char('"'))
                inString = false;
            continue;
        }
        if (c == QLatin1Char('"')) {
            inString = true;
            current += c;
            continue;
        }
        if (c.isSpace())
            continue;
        if (c.unicode() > 127)
            return false;
        if (c == QLatin1Char('{') || c == QLatin1Char('['))
            ++depth;
        else if ((c == QLatin1Char('}') || c == QLatin1Char(']')) && --depth < 0)
            return false;
        if (c == QLatin1Char(',') && depth == 0) {
            if (current.isEmpty())
                return false;
            items->append(current);
            current.clear();
            continue;
        }
        current += c;
    }
    if (inString || depth != 0)
        return false;
    if (!current.isEmpty())
        items->append(current);
    else if (!items->isEmpty())
        return false; // a comma at the end
    return true;
}

Source::Source(EngineLink *link, QObject *parent)
    : QObject(parent)
    , m_file(QDir::homePath() + "/settings.ini", QSettings::IniFormat)
    , m_link(link)
    , m_master(m_file.value("master", false).toBool())
    // Before 0.1.0.16 the boot timer followed the master switch: an install without the key keeps that.
    , m_boot(m_file.value("boot", m_file.value("master", false)).toBool())
    , m_checked(false)
    , m_again(false)
    , m_warnedRoot(false)
    , m_refusals(0)
    , m_stopping(false)
    , m_restarting(false)
    , m_stage(Idle)
{
    // AutoRoot v4 ships __root (setuid and setgid root); older setups have only u_root.
    if (QFile::exists("/base/bin/__root"))
        m_helper = "/base/bin/__root";
    else if (QFile::exists("/base/bin/u_root"))
        m_helper = "/base/bin/u_root";
    connect(link->invoker(), SIGNAL(invoked(const bb::system::InvokeRequest &)), this,
            SLOT(invoked(const bb::system::InvokeRequest &)));
    m_process.setProcessChannelMode(QProcess::MergedChannels);
    connect(&m_process, SIGNAL(finished(int,QProcess::ExitStatus)), this, SLOT(processFinished()));
    connect(&m_process, SIGNAL(error(QProcess::ProcessError)), this, SLOT(processError(QProcess::ProcessError)));
    m_watchdog.setSingleShot(true);
    m_watchdog.setInterval(30000);
    connect(&m_watchdog, SIGNAL(timeout()), this, SLOT(rootTimedOut()));
    // Kept now, so a later change of the master switch does not change what the default was.
    if (!m_file.contains("boot")) {
        m_file.setValue("boot", m_boot);
        m_file.sync();
    }
    // A timer that stands from the last run refuses the registration (BadRequest, 12292): it is removed
    // and registered again once (bootTimerReplied). With the master switch off there is no timer.
    if (m_boot && m_master)
        applyBootTimer(true);
}

void Source::setMaster(bool on)
{
    if (on == m_master)
        return;
    m_master = on;
    m_file.setValue("master", on);
    m_file.sync();
    emit masterChanged();
    // The engine serves the accounts or stops serving them, and leaves by itself when off and unused.
    QVariantMap command;
    command.insert("cmd", "master.apply");
    m_link->send(command);
    // The boot timer stands only while the switch is on (and "Start at boot" with it).
    if (m_boot)
        applyBootTimer(on);
    m_warnedRoot = false;
    maybeSync(false);
}

void Source::setBootStart(bool on)
{
    if (on == m_boot)
        return;
    m_boot = on;
    m_file.setValue("boot", on);
    m_file.sync();
    if (m_master) // off: the timer is already gone
        applyBootTimer(on);
    emit bootStartChanged();
}

// A recurring timer on the engine's headless target, which survives reboots: the fires before root is
// up fail, the first after starts the engine, and one that finds it running does nothing. Every 6
// minutes is the shortest the service takes.
void Source::applyBootTimer(bool on)
{
    sendBootTimer(on ? BootRegister : BootDeregister);
}

void Source::sendBootTimer(BootStep step)
{
    bb::system::InvokeManager *invoker = m_link->invoker();
    bb::system::InvokeReply *answer = 0;
    if (step == BootRegister || step == BootRegisterAgain) {
        bb::system::InvokeRecurrenceRule rule(bb::system::InvokeRecurrenceRuleFrequency::Minutely,
                                              bb::system::InvokeDateTime(QDate::currentDate(), QTime(0, 0)));
        rule.setInterval(6);
        if (!rule.isValid()) {
            qWarning("boot timer: the rule is not valid");
            return;
        }
        answer = invoker->registerTimer(bb::system::InvokeTimerRequest(kBootTimer, rule, "com.zsavajji.tendrive.service"));
    } else {
        answer = invoker->deregisterTimer(kBootTimer);
    }
    if (!answer) {
        qWarning("boot timer: request not sent");
        return;
    }
    answer->setProperty("step", int(step));
    connect(answer, SIGNAL(finished()), this, SLOT(bootTimerReplied()));
}

// The replies chain: a registration refused with BadRequest (the timer is already registered, as after
// every start but the first) is followed by one deregistration and one more registration, and nothing
// after that, so there is no loop.
void Source::bootTimerReplied()
{
    bb::system::InvokeReply *answer = qobject_cast<bb::system::InvokeReply *>(sender());
    if (!answer)
        return;
    const int step = answer->property("step").toInt();
    const bool failed = answer->error() != bb::system::InvokeReplyError::None;
    if (step == BootRegister && answer->error() == bb::system::InvokeReplyError::BadRequest) {
        qDebug("boot timer: already registered, registering it again");
        sendBootTimer(BootDeregisterFirst);
    } else if (step == BootDeregisterFirst) {
        // Whatever the answer, one more registration (a switch may have been turned off meanwhile).
        if (m_boot && m_master)
            sendBootTimer(BootRegisterAgain);
    } else if (failed) {
        qWarning("boot timer: failed, step %d, %d %d", step, int(answer->error()), answer->errorCode());
    } else if (step == BootDeregister) {
        qDebug("boot timer: removed");
    } else {
        qDebug("boot timer: %s", step == BootRegisterAgain ? "registered again" : "registered");
    }
    answer->deleteLater();
}

void Source::openBrowser(const QString &url)
{
    invokeOpen("sys.browser", url);
}

void Source::openWith(const QString &target, const QString &url)
{
    if (target.isEmpty())
        return;
    m_file.setValue("browser", target);
    m_file.sync();
    invokeOpen(target, url);
}

QString Source::lastBrowser() const
{
    return m_file.value("browser").toString();
}

void Source::invokeOpen(const QString &target, const QString &url)
{
    if (!url.startsWith("http://") && !url.startsWith("https://"))
        return;
    bb::system::InvokeRequest request;
    request.setTarget(target);
    request.setAction("bb.action.OPEN");
    request.setUri(QUrl(url));
    bb::system::InvokeTargetReply *answer = m_link->invoker()->invoke(request);
    if (answer)
        answer->setParent(this);
}

// The apps that take bb.action.OPEN for this address (the phone's Browser, and whatever else registered
// for http: other browsers, Android apps). The URI alone selects them; the MIME type is inferred from it.
void Source::findBrowsers(const QString &url, bool withSystem)
{
    bb::system::InvokeQueryTargetsRequest request;
    request.setAction("bb.action.OPEN");
    request.setUri(QUrl(url));
    request.setTargetTypes(bb::system::InvokeTarget::Application | bb::system::InvokeTarget::Card);
    bb::system::InvokeQueryTargetsReply *answer = m_link->invoker()->queryTargets(request);
    if (!answer) {
        qWarning("browsers: request not sent");
        emit browsersFound(QVariantList(), url);
        return;
    }
    answer->setParent(this);
    answer->setProperty("url", url);
    answer->setProperty("withSystem", withSystem);
    connect(answer, SIGNAL(finished()), this, SLOT(browsersReplied()));
}

void Source::browsersReplied()
{
    bb::system::InvokeQueryTargetsReply *answer = qobject_cast<bb::system::InvokeQueryTargetsReply *>(sender());
    if (!answer)
        return;
    QVariantList found;
    if (answer->error() == bb::system::InvokeReplyError::None) {
        QSet<QString> seen;
        foreach (const bb::system::InvokeAction &action, answer->actions()) {
            foreach (const bb::system::InvokeTarget &target, action.targets()) {
                const QString key = target.name();
                if (key.isEmpty() || key.startsWith("com.zsavajji.tendrive") || seen.contains(key))
                    continue;
                seen.insert(key);
                QVariantMap item;
                item["key"] = key;
                item["label"] = target.label().isEmpty() ? key : target.label();
                found << item;
            }
        }
        // The phone's own Browser is too old for the sign-ins: it is offered only when nothing else is.
        if (found.size() > 1 && !answer->property("withSystem").toBool()) {
            for (int i = 0; i < found.size(); ++i) {
                if (found.at(i).toMap().value("key").toString() == "sys.browser") {
                    found.removeAt(i);
                    break;
                }
            }
        }
    } else {
        qWarning("browsers: failed, %d %d", int(answer->error()), answer->errorCode());
    }
    emit browsersFound(found, answer->property("url").toString());
    answer->deleteLater();
}

void Source::update(const QVariantList &remotes, const QString &secret)
{
    m_secret = secret;
    m_enabled.clear();
    m_allNames.clear();
    // A new source goes to the File Manager only once its server answers: todtm probes it at once, and
    // a source it found dead stays broken until todtm restarts (an SFTP account takes seconds to connect).
    // One registered before stays while its server is down (a reboot, no network), so sources do not flicker.
    const QStringList registered = m_file.value("previous").toStringList();
    foreach (const QVariant &item, remotes) {
        const QVariantMap remote = item.toMap();
        Entry entry;
        entry.name = remote.value("name").toString();
        entry.port = remote.value("port").toInt();
        m_allNames << entry.name;
        if (remote.value("enabled").toBool() && (remote.value("serving").toBool() || registered.contains(entry.name)))
            m_enabled.append(entry);
    }
    maybeSync(false);
}

void Source::setStage(Stage stage)
{
    const bool was = busy();
    m_stage = stage;
    if (was != busy())
        emit busyChanged();
}

void Source::finish(const QString &message)
{
    setStage(Idle);
    if (!message.isEmpty())
        emit outcome(message);
    if (m_again) {
        m_again = false;
        maybeSync(false);
    }
}

// What would have to be on the phone: the master switch on, the enabled accounts and their ports.
void Source::maybeSync(bool forced)
{
    if (m_secret.isEmpty())
        return; // no status yet
    QList<Entry> wanted;
    if (m_master)
        wanted = m_enabled;
    QStringList parts;
    foreach (const Entry &entry, wanted)
        parts << entry.name + ":" + QString::number(entry.port);
    // In the user's order (the engine's list), not sorted: a reorder must run a sync.
    const QString signature = m_secret + "|" + parts.join(",");
    const QStringList previous = m_file.value("previous").toStringList();
    if (!forced && m_checked && signature == m_file.value("signature").toString())
        return;
    if (wanted.isEmpty() && previous.isEmpty()) {
        m_checked = true;
        m_file.setValue("signature", signature);
        return; // never used: nothing to do, and no root needed
    }
    if (m_stage != Idle) {
        m_again = true;
        return;
    }
    if (m_helper.isEmpty()) {
        if (!m_warnedRoot) {
            m_warnedRoot = true;
            emit outcome(tr("Root is not available: Tendrive needs AutoRoot v4 with root enabled (/var/rootdata/use.root)."));
        }
        return;
    }
    // This text runs as root: every name and the secret are checked before they go into it.
    foreach (const Entry &entry, wanted) {
        if (!validName(entry.name) || entry.port < 1024 || entry.port > 65535) {
            emit outcome(tr("The account name \"%1\" cannot be shown in the File Manager.").arg(entry.name));
            return;
        }
    }
    foreach (const QString &name, previous) {
        if (!validName(name)) {
            emit outcome(tr("The list of earlier sources is damaged; nothing was changed."));
            return;
        }
    }
    if (!validSecret(m_secret)) {
        emit outcome(tr("The engine gave no usable secret; nothing was changed."));
        return;
    }
    m_checked = true;
    m_wanted = wanted;
    m_previous = previous;
    m_signature = signature;
    // First: read the servers list as root, which says what must be kept.
    QString script = "cat /pps/system/cfs/webdav/status 2>&1\necho " + QString(kStatusMark) + "\n";
    // A name is taken when Shared has a real file or folder of that name, or when the File Manager has
    // a source of that name that is not a WebDAV one (todtm's): neither is ours to replace.
    foreach (const Entry &entry, wanted) {
        const QString s = "\"/accounts/1000/shared/" + entry.name + "\"";
        const QString r = "\"/pps/system/filesystem/remote/" + entry.name + "\"";
        script += "if [ -e " + s + " ] && [ ! -L " + s + " ]; then echo \"taken " + entry.name + "\"\n"
            "elif [ -e " + r + " ] && ! grep -q \"app_name::sys.cfs.webdav.todtm\" " + r + "; then echo \"taken "
            + entry.name + "\"\n"
            "elif [ -L " + s + " ] && [ -e " + r + " ]; then chmod 666 " + r + "; echo \"have " + entry.name + "\"; fi\n";
    }
    startRoot(Reading, script, QString());
}

// The helper is started as MemoryPatch::runRoot does: a minimal environment, every descriptor from 3 up
// closed on exec, the script on stdin. The list for the status object goes in an environment variable,
// never in the text of the script.
void Source::startRoot(Stage stage, const QString &script, const QString &list)
{
    QProcessEnvironment env;
    env.insert("PATH", "/proc/boot:/bin:/usr/bin:/sbin:/usr/sbin:/base/bin");
    env.insert("HOME", "/root");
    env.insert("TD_LIST", list);
    m_process.setProcessEnvironment(env);
    setStage(stage);
    // Cascades leaves the app's navigator, GPU, screen, input and PPS connections open across exec; the
    // root shell would inherit them, and the system ends every process holding them when the app exits.
    for (long fd = 3, max = sysconf(_SC_OPEN_MAX); fd < max; ++fd)
        fcntl((int)fd, F_SETFD, FD_CLOEXEC);
    m_process.start(m_helper, QStringList());
    if (m_stage == Idle)
        return; // a start that failed at once was handled by processError()
    m_watchdog.start();
    m_process.write(("cd /\n" + script + "exit\n").toUtf8());
    m_process.closeWriteChannel();
}

void Source::processError(QProcess::ProcessError error)
{
    if (error != QProcess::FailedToStart || m_stage == Idle)
        return;
    m_watchdog.stop();
    if (m_stage == Measuring) {
        const QString name = m_target;
        finish(QString());
        emit cacheMeasured(name, -1);
        return;
    }
    finish(tr("Could not start the root helper %1.").arg(m_helper));
}

void Source::rootTimedOut()
{
    qWarning("root helper: no end after 30 s, killing it");
    m_process.kill(); // finished() follows, and the stage's handler reads what there is
}

// The Hub notification's tap: the data is "<account>\n<folder>".
void Source::invoked(const bb::system::InvokeRequest &request)
{
    if (request.action() != "com.zsavajji.tendrive.CONFLICTS")
        return;
    const QStringList parts = QString::fromUtf8(request.data()).split('\n', QString::SkipEmptyParts);
    if (parts.size() == 2)
        emit conflictsInvoked(parts.at(0), parts.at(1));
}

void Source::processFinished()
{
    m_watchdog.stop();
    const QString text = QString::fromUtf8(m_process.readAll());
    switch (m_stage) {
    case Reading: readFinished(text); break;
    case Writing: writeFinished(text); break;
    case Freeing: freeFinished(text); break;
    case Measuring: measureFinished(text); break;
    default: break;
    }
}

void Source::readFinished(const QString &text)
{
    const int mark = text.indexOf(kStatusMark);
    if (mark < 0) {
        finish(tr("The root helper gave no answer. Is root enabled in AutoRoot (/var/rootdata/use.root)?"));
        return;
    }
    const QString status = text.left(mark);
    const QStringList have = text.mid(mark).split('\n').filter(QRegExp("^have "));
    // A taken name is left alone entirely: no entry in the servers list, no link, no record.
    m_taken.clear();
    foreach (const QString &l, text.mid(mark).split('\n')) {
        if (l.trimmed().startsWith("taken "))
            m_taken << l.trimmed().mid(6);
    }
    QList<Entry> free;
    foreach (const Entry &entry, m_wanted) {
        if (!m_taken.contains(entry.name))
            free.append(entry);
    }
    m_wanted = free;
    // The servers line. None at all is an empty list; one that does not parse is not touched.
    QString line;
    foreach (const QString &l, status.split('\n')) {
        if (l.startsWith("servers:json:"))
            line = l.mid(13).trimmed();
    }
    QStringList items;
    if (!line.isEmpty() && !splitArray(line, &items)) {
        finish(tr("The File Manager's list of servers could not be read, so nothing was changed."));
        return;
    }
    m_others.clear();
    QStringList mine;
    foreach (const Entry &entry, m_wanted)
        mine << entry.name;
    bool unchanged = true;  // every wanted entry is already there as it would be written
    int found = 0;
    QStringList foundNames; // ours, in the order the File Manager's list has them
    foreach (const QString &item, items) {
        JsonDataAccess json;
        const QVariant doc = json.loadFromBuffer(item.toUtf8());
        if (json.hasError() || doc.type() != QVariant::Map || !doc.toMap().value("server_name").canConvert(QVariant::String)) {
            finish(tr("The File Manager's list of servers could not be read, so nothing was changed."));
            return;
        }
        const QVariantMap entry = doc.toMap();
        const QString name = entry.value("server_name").toString();
        if (m_previous.contains(name) || mine.contains(name)) {
            foreach (const Entry &wanted, m_wanted) {
                if (wanted.name == name && entry.value("port").toInt() == wanted.port
                    && entry.value("password").toString() == m_secret) {
                    ++found;
                    foundNames << name;
                }
            }
            continue; // ours, from before: written again below
        }
        m_others << item;
    }
    if (found != m_wanted.size() || have.size() != m_wanted.size() || foundNames != mine)
        unchanged = false; // a different order is a change: the list is written again
    foreach (const QString &name, m_previous) {
        if (!mine.contains(name))
            unchanged = false;
    }
    if (unchanged) {
        // Everything wanted is there; after a reboot the engine put it there (engine/sources.go), so the list of
        // our sources must still learn the names, or a later switch-off would leave them in the File Manager.
        m_file.setValue("previous", mine);
        m_file.setValue("signature", m_signature);
        m_file.sync();
        finish(m_taken.isEmpty() ? QString() : takenText(m_taken));
        return;
    }

    QStringList list = m_others;
    foreach (const Entry &entry, m_wanted) {
        list << QString("{\"server_name\":\"%1\",\"server_addr\":\"http://u:%2@127.0.0.1\",\"username\":\"u\","
                        "\"password\":\"%2\",\"port\":%3}").arg(entry.name, m_secret).arg(entry.port);
    }
    QString script;
    script += "S=/accounts/1000/shared\nR=/pps/system/filesystem/remote\n";
    // A here-document, not echo: ksh's echo reads backslashes, and another app's entry may hold some.
    script += "cat >> /pps/system/cfs/webdav/status <<TD_EOF || echo \"fail servers\"\n"
              "servers:json:[$TD_LIST]\n"
              "TD_EOF\n";
    foreach (const QString &name, m_previous) {
        if (mine.contains(name))
            continue;
        // Only a link: a real folder of that name is not ours.
        script += "if [ -L \"$S/" + name + "\" ]; then rm -f \"$S/" + name + "\"; fi\n";
        script += "rm -f \"$R/" + name + "\"\necho \"removed " + name + "\"\n";
    }
    if (!m_wanted.isEmpty())
        script += "APP=$(echo /accounts/1000/appserv/sys.cfs.webdav.todtm.*)\n";
    foreach (const Entry &entry, m_wanted) {
        const QString n = entry.name;
        script += "if [ ! -d \"$APP\" ]; then echo \"fail " + n + "\"\n"
            "elif [ -e \"$S/" + n + "\" ] && [ ! -L \"$S/" + n + "\" ]; then echo \"taken " + n + "\"\n"
            "else\n"
            "rm -f \"$S/" + n + "\"\n"
            "if ln -s \"$APP/fs/mounts/" + n + "\" \"$S/" + n + "\" && cat > \"$R/" + n + "\" <<PPS_EOF\n"
            "name::" + n + "\n"
            "app_name::${APP##*/}\n"
            "_SERVICEPATH::$APP/fs/mounts\n"
            "mount::$APP/fs/mounts/" + n + "\n"
            "public::/accounts/1000/shared/" + n + "\n"
            "online::true\n"
            "perimeter::personal\n"
            "pausable::false\n"
            "pinnable::false\n"
            "supports_extended_provider_data::false\n"
            "PPS_EOF\n"
            "then chmod 666 \"$R/" + n + "\"; echo \"ok " + n + "\"; else echo \"fail " + n + "\"; fi\n"
            "fi\n";
    }
    script += "if pidin arg | grep \"sys.cfs.webdav.todtm\" | grep -v grep >/dev/null; then echo \"todtm running\"; "
              "else echo \"todtm stopped\"; fi\n";
    startRoot(Writing, script, list.join(","));
}

static QString takenText(const QStringList &taken)
{
    return Source::tr("The name is already used in Shared or by another source: %1. Remove the account and add it under another name.")
        .arg(taken.join(", "));
}

void Source::writeFinished(const QString &text)
{
    // Only what the script said it did counts: a helper that died half way did not do the rest.
    QStringList ok, removed, taken = m_taken;
    bool todtm = false, serversFailed = false;
    foreach (const QString &l, text.split('\n')) {
        const QString line = l.trimmed();
        if (line.startsWith("ok "))
            ok << line.mid(3);
        else if (line.startsWith("removed "))
            removed << line.mid(8);
        else if (line.startsWith("taken "))
            taken << line.mid(6);
        else if (line == "fail servers")
            serversFailed = true;
        else if (line == "todtm running")
            todtm = true;
    }
    QStringList failed, keep;
    foreach (const Entry &entry, m_wanted) {
        if (ok.contains(entry.name))
            keep << entry.name;
        else if (!taken.contains(entry.name))
            failed << entry.name;
    }
    // A source of ours that was not set up again, or not removed, is still ours to remove later.
    foreach (const QString &name, m_previous) {
        if (!keep.contains(name) && !removed.contains(name))
            keep << name;
    }
    m_file.setValue("previous", keep);
    m_file.setValue("signature", m_signature);
    m_file.sync();
    // The File Manager's service reads the servers list only at its start: a source added or removed (a
    // rename is both) while it runs stays broken until it restarts. A port or secret rewrite changes no name.
    QStringList changed;
    foreach (const QString &name, ok) {
        if (!m_previous.contains(name))
            changed << name;
    }
    changed << removed;
    const bool offerRestart = todtm && !serversFailed && !changed.isEmpty();
    QStringList parts;
    if (serversFailed)
        parts << tr("Could not write the File Manager's list of servers.");
    if (!failed.isEmpty())
        parts << tr("Could not set up: %1.").arg(failed.join(", "));
    if (!taken.isEmpty())
        parts << takenText(taken);
    // With the restart dialog coming, only problems go in a toast (it would cover the dialog).
    if (!offerRestart) {
        if (parts.isEmpty())
            parts << tr("Done.");
        if (todtm && !m_wanted.isEmpty())
            parts << tr("The File Manager shows the change about a minute after it was closed.");
    }
    finish(parts.join(" "));
    if (offerRestart)
        emit restartOffered(changed);
}

void Source::freeSpace()
{
    startFree(m_allNames);
}

void Source::freeAccountSpace(const QString &name)
{
    startFree(validName(name) && m_allNames.contains(name) ? QStringList(name) : QStringList());
}

// The root lines that clear the cache of each valid name in todtm's data; count is how many names there were.
static QString clearLines(const QStringList &names, int &count)
{
    QString script = "D=$(echo /accounts/1000/appdata/sys.cfs.webdav.todtm.*)\n"
                     "if [ -z \"$D\" ] || [ ! -d \"$D\" ]; then echo \"no appdata\"; exit; fi\n";
    count = 0;
    foreach (const QString &name, names) {
        if (!validName(name))
            continue;
        ++count;
        script += "if [ -d \"$D/data/cfs/" + name + "/cache\" ]; then rm -rf \"$D/data/cfs/" + name + "/cache\" && echo \"cleared "
            + name + "\"; fi\n";
    }
    return script;
}

void Source::startFree(const QStringList &names)
{
    if (m_helper.isEmpty()) {
        emit outcome(tr("Root is not available: Tendrive needs AutoRoot v4 with root enabled (/var/rootdata/use.root)."));
        return;
    }
    if (m_stage != Idle)
        return;
    int count;
    const QString clear = clearLines(names, count);
    if (count == 0) {
        emit outcome(tr("There is nothing to clear."));
        return;
    }
    m_freeNames = names;
    m_stopping = false;
    m_restarting = false;
    startRoot(Freeing, "if pidin arg | grep \"sys.cfs.webdav.todtm\" | grep -v grep >/dev/null; then echo \"todtm running\"; exit; fi\n"
                       + clear, QString());
}

// SIGTERM to todtm's pids only (never by name), up to 10 s for them to go (the helper's watchdog is 30 s), no
// SIGKILL. Prints "todtm running" if it is still there, else "stopped todtm".
static QString stopTodtmScript()
{
    // T prints todtm's pids: the first field of each line, digits only.
    return "T() { pidin -f an | grep \"sys.cfs.webdav.todtm\" | grep -v grep | sed -n 's/^ *\\([0-9][0-9]*\\) .*/\\1/p'; }\n"
        "for p in $(T); do kill -TERM $p; done\n"
        "for i in 1 2 3 4 5 6 7 8 9 10; do\n"
        "if [ -z \"$(T)\" ]; then break; fi\n"
        "sleep 1\n"
        "done\n"
        "if [ -n \"$(T)\" ]; then echo \"todtm running\"; exit; fi\n"
        "echo \"stopped todtm\"\n";
}

// Stops todtm (stopTodtmScript), then clears the caches of these accounts.
void Source::stopAndFree(const QStringList &names)
{
    if (m_helper.isEmpty()) {
        emit outcome(tr("Root is not available: Tendrive needs AutoRoot v4 with root enabled (/var/rootdata/use.root)."));
        return;
    }
    if (m_stage != Idle)
        return;
    int count;
    const QString clear = clearLines(names, count);
    if (count == 0) {
        emit outcome(tr("There is nothing to clear."));
        return;
    }
    m_freeNames = names;
    m_stopping = true;
    m_restarting = false;
    startRoot(Freeing, stopTodtmScript() + clear, QString());
}

// Stops todtm and nothing else: the File Manager reads the servers list only when its service starts, and the
// system starts it again when a source is opened. Offered by restartOffered.
void Source::restartTodtm()
{
    if (m_helper.isEmpty()) {
        emit outcome(tr("Root is not available: Tendrive needs AutoRoot v4 with root enabled (/var/rootdata/use.root)."));
        return;
    }
    if (m_stage != Idle)
        return;
    m_freeNames.clear();
    m_stopping = true;
    m_restarting = true;
    startRoot(Freeing, stopTodtmScript(), QString());
}

void Source::measureCache(const QString &name)
{
    if (!validName(name))
        return;
    if (m_helper.isEmpty() || m_stage != Idle) {
        emit cacheMeasured(name, -1);
        return;
    }
    m_target = name;
    startRoot(Measuring,
        "D=$(echo /accounts/1000/appdata/sys.cfs.webdav.todtm.*)\n"
        "if [ -d \"$D/data/cfs/" + name + "/cache\" ]; then du -sk \"$D/data/cfs/" + name + "/cache\"; else echo \"none\"; fi\n",
        QString());
}

// No toast: the stage ends silently (finish() with no text) and the page gets the number.
void Source::measureFinished(const QString &text)
{
    const QString name = m_target;
    double bytes = -1;
    foreach (const QString &l, text.split('\n')) {
        const QString line = l.trimmed();
        if (line == "none") {
            bytes = 0;
            break;
        }
        QRegExp du("(\\d+)\\s.*");
        if (du.exactMatch(line)) {
            bytes = du.cap(1).toDouble() * 1024;
            break;
        }
    }
    finish(QString());
    emit cacheMeasured(name, bytes);
}

void Source::freeFinished(const QString &text)
{
    QStringList cleared;
    foreach (const QString &l, text.split('\n')) {
        if (l.trimmed().startsWith("cleared "))
            cleared << l.trimmed().mid(8);
    }
    const bool running = text.contains("todtm running");
    const bool stopped = m_stopping && text.contains("stopped todtm");
    if (m_restarting) {
        m_restarting = false;
        if (stopped)
            m_refusals = 0; // todtm is no longer in the way
        finish(stopped ? tr("Restarted the File Manager's cloud service. Open the source again.")
                       : tr("The File Manager's cloud service did not stop."));
        return;
    }
    if (running && m_stopping) {
        finish(tr("The File Manager's cloud service did not stop. Nothing was cleared."));
    } else if (running) {
        // The third refusal in a row (and later ones) asks instead of saying it again.
        if (++m_refusals >= 3) {
            finish(QString());
            emit stopOffered(m_freeNames);
        } else {
            finish(tr("The File Manager is using the sources. Close it, wait a minute and try again."));
        }
    } else {
        m_refusals = 0; // todtm was not in the way: the clear ran
        if (stopped && cleared.isEmpty())
            finish(tr("Stopped the File Manager's cloud service; there was nothing to clear."));
        else if (stopped)
            finish(tr("Stopped the File Manager's cloud service and cleared the cache of: %1.").arg(cleared.join(", ")));
        else if (cleared.isEmpty())
            finish(tr("There was nothing to clear."));
        else
            finish(tr("Cleared the cache of: %1.").arg(cleared.join(", ")));
    }
    foreach (const QString &name, cleared)
        emit cacheMeasured(name, 0);
}
