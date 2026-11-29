#include "MemoryPatch.h"

#include <QDir>
#include <QFile>
#include <QProcessEnvironment>
#include <QStringList>

#include <bb/cascades/Application>

#include <fcntl.h>
#include <unistd.h>

static const char *kResultFile = "/accounts/1000/shared/documents/tendrive-memory-patch.txt";
static const char *kAddonStart = "/var/addons/headless-mem/init/start.sh";
static const char *kMarker = "Installation completed successfully.";

MemoryPatch::MemoryPatch(QObject *parent)
    : QObject(parent), m_installed(QFile::exists(kAddonStart)), m_busy(false), m_closing(false)
{
    // AutoRoot v4 ships __root (setuid and setgid root); older setups have only u_root.
    if (QFile::exists("/base/bin/__root"))
        m_helper = "/base/bin/__root";
    else if (QFile::exists("/base/bin/u_root"))
        m_helper = "/base/bin/u_root";
    else
        m_headline = tr("Root is not available: Tendrive needs AutoRoot v4 with root enabled (/var/rootdata/use.root).");

    m_process.setProcessChannelMode(QProcess::MergedChannels);
    connect(&m_process, SIGNAL(finished(int,QProcess::ExitStatus)),
            this, SLOT(processFinished(int,QProcess::ExitStatus)));
    connect(&m_process, SIGNAL(readyReadStandardOutput()), this, SLOT(outputReady()));
    connect(&m_process, SIGNAL(error(QProcess::ProcessError)),
            this, SLOT(processError(QProcess::ProcessError)));
}

void MemoryPatch::fail(const QString &headline)
{
    m_headline = headline;
    emit changed();
    emit finished(false);
}

void MemoryPatch::install()
{
    if (m_busy)
        return;
    if (m_helper.isEmpty()) {
        fail(m_headline); // the constructor's no-root text, still there: nothing clears it before a run
        return;
    }
    // The bar's app/native/ is the folder the app runs from.
    const QString zip = QDir::currentPath() + "/app/native/headless-mem.zip";
    if (!QFile::exists(zip)) {
        fail(tr("The memory addon (headless-mem.zip) is missing from this app."));
        return;
    }
    /* The installer launches the addon's start.sh in the background and returns before it has patched
     * authman (its own log says so): the run ends once a new [HMEM] line is in installer.log, or after 20 s.
     * The engine is not ended here: the navigator keeps the app's capabilities, the 30 MB limit with them,
     * from the app's first launch until every process of the app has ended (seen on the phone, 2026-11-17),
     * and this UI is one of them. closeAll() ends both. */
    runRoot("L=/var/log/installer.log; n0=$(grep -c HMEM $L 2>/dev/null); "
            "/var/rootdata/installer \"$TD_ZIP\" </dev/null; "
            "i=0; while [ $i -lt 20 ] && [ \"$(grep -c HMEM $L 2>/dev/null)\" = \"${n0:-0}\" ]; do sleep 1; i=$((i+1)); done; "
            "grep HMEM $L 2>/dev/null; true",
            zip);
}

/* Ends the engine and this UI, so that no process of the app is left and the navigator forgets the
 * capabilities it read at the first launch. Not `slay` by a name for the UI: its process is bin/cascades,
 * the launcher's own name, shared with every Cascades app. The engine (tendrived, a unique name) is slain
 * by the root commands, which run as a new application and so outlive the UI; the UI quits itself, as
 * soon as the root shell reports that those commands are started (the engine link would start a slain
 * engine again while the UI lives). The sleep lets the UI be gone first. */
void MemoryPatch::closeAll()
{
    if (m_busy || m_helper.isEmpty())
        return;
    m_closing = true;
    runRoot("sleep 3; slay -f tendrived 2>/dev/null; true", QString());
}

void MemoryPatch::runRoot(const QString &commands, const QString &zip)
{
    const QString patcher = QDir::currentPath() + "/app/native/td-install-patcher";
    if (!QFile::exists(patcher)) {
        fail(tr("The helper td-install-patcher is missing from this app."));
        return;
    }

    /* Only what the commands need. The app's own environment (a relative LD_LIBRARY_PATH, the
     * sandbox HOME and TMPDIR) must not leak into a root shell, nor into the processes the
     * installer starts from it. The zip path and the commands reach the root shell only in
     * environment variables, never inside its command text, so no quoting is needed. */
    QProcessEnvironment env;
    env.insert("PATH", "/proc/boot:/bin:/usr/bin:/sbin:/usr/sbin:/base/bin");
    env.insert("HOME", "/root");
    env.insert("TD_ZIP", zip);
    env.insert("TD_CMD", commands);
    /* On BB10 the system ends every process carrying an app's id when the app exits, and children
     * inherit it, so the commands are started through td-install-patcher, which gives them a new id
     * and session. Their output goes to a file, not the pipe to this app. The root shell only waits
     * for the .done file and prints it; if the app closes midway, the commands still finish. */
    env.insert("TD_PATCHER", patcher);
    m_process.setProcessEnvironment(env);

    m_headline.clear();
    /* Busy before start(): a start that fails at once reports through processError() inside
     * start() itself, which must find the run in progress to end it. */
    m_busy = true;
    emit changed();

    /* Cascades leaves the app's navigator, GPU, screen, input and PPS connections open across
     * exec. Without this the root shell inherits them, and through the installer so do the
     * processes it starts; when the app exits, the system ends every process holding them.
     * QProcess makes its own pipes after this, so they are not affected. */
    for (long fd = 3, max = sysconf(_SC_OPEN_MAX); fd < max; ++fd)
        fcntl((int)fd, F_SETFD, FD_CLOEXEC);

    m_process.start(m_helper, QStringList());
    if (!m_busy)
        return;
    /* QProcess keeps what is written until the helper is running; closing the channel gives the
     * root shell its EOF once the commands are through, so it exits after them. */
    m_process.write(
        "cd /\n"
        "export TD_OUT=/var/tmp/td-patch.$$\n"
        "H=/var/tmp/td-install-patcher.$$\n"
        "cp \"$TD_PATCHER\" \"$H\" && chmod 755 \"$H\" && /proc/boot/pathtrust \"!$H\" >/dev/null 2>&1\n"
        "if ! \"$H\" sh -c 'sh -c \"$TD_CMD\" </dev/null >\"$TD_OUT\" 2>&1; "
        "mv \"$TD_OUT\" \"$TD_OUT.done\"' </dev/null >/dev/null 2>&1; then\n"
        "echo \"Could not start the commands as a new application (td-install-patcher).\"\n"
        "rm -f \"$H\"\n"
        "exit\n"
        "fi\n"
        "rm -f \"$H\"\n"
        "echo \"[spawned]\"\n"
        "while [ ! -f \"$TD_OUT.done\" ]; do sleep 1; done\n"
        "cat \"$TD_OUT.done\"\n"
        "rm -f \"$TD_OUT.done\"\n");
    m_process.closeWriteChannel();
}

/* Only a closing run reads the output as it comes: the install's output is read whole at the end. */
void MemoryPatch::outputReady()
{
    if (m_closing && m_process.peek(256).contains("[spawned]"))
        bb::cascades::Application::instance()->quit();
}

void MemoryPatch::processFinished(int exitCode, QProcess::ExitStatus status)
{
    Q_UNUSED(exitCode);
    Q_UNUSED(status);
    if (!m_busy)
        return;
    if (m_closing) {
        bb::cascades::Application::instance()->quit(); // the marker never came: the engine is still slain
        return;
    }

    /* The helper always exits 0, so only the output tells success from failure. */
    const QByteArray data = m_process.readAll();
    const QString text = QString::fromUtf8(data);
    const bool ok = text.contains(kMarker);

    // The whole output, for the user to read in Documents (the app has access_shared).
    QFile file(kResultFile);
    if (file.open(QIODevice::WriteOnly | QIODevice::Truncate))
        file.write(data);
    file.close();

    if (text.trimmed().isEmpty())
        m_headline = tr("The root helper gave no output. Is root enabled in AutoRoot (/var/rootdata/use.root)?");
    else if (ok)
        m_headline = tr("Installed. Tendrive has to close once to use the new memory limit: open it again afterwards.");
    else
        m_headline = tr("The install did not finish. The output is in Documents, tendrive-memory-patch.txt.");

    m_installed = QFile::exists(kAddonStart);
    m_busy = false;
    emit changed();
    emit finished(ok);
}

/* Only a failed start needs handling here: after any other error finished() still follows. */
void MemoryPatch::processError(QProcess::ProcessError error)
{
    if (error != QProcess::FailedToStart || !m_busy)
        return;
    m_busy = false;
    m_closing = false;
    fail(tr("Could not start the root helper %1.").arg(m_helper));
}
