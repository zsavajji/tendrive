#ifndef ENGINELINK_H
#define ENGINELINK_H

#include <bb/system/InvokeManager>
#include <QElapsedTimer>
#include <QObject>
#include <QSet>
#include <QString>
#include <QTcpSocket>
#include <QTimer>
#include <QVariant>
#include <QVariantMap>

// The UI's side of docs/protocol.md: starts the engine through its invoke target, reads engine.json,
// connects to 127.0.0.1, says hello with the token, then speaks NDJSON. When the link drops or the
// engine is not there it starts the engine again: every 300 ms for 5 s, then every 5 s; a START that
// the system refuses doubles the wait before the next one (1.5 s up to 60 s).
class EngineLink : public QObject
{
    Q_OBJECT
    Q_PROPERTY(bool connected READ connected NOTIFY connectedChanged)
    // True once the link has been gone for 10 s straight: the UI says so then, not while the engine
    // is still waking (the first start takes a few seconds).
    Q_PROPERTY(bool down READ down NOTIFY downChanged)
public:
    explicit EngineLink(QObject *parent = 0);
    ~EngineLink();

    bool connected() const { return m_authed; }
    bool down() const { return m_down; }
    bb::system::InvokeManager *invoker() const { return m_invoker; }

    // Begins connecting (and keeps at it).
    Q_INVOKABLE void start();
    // The "Try again" button: a new round of quick attempts now.
    Q_INVOKABLE void retry();
    // Sends the command map ({"cmd": ..., fields}) with a fresh id and returns that id; "" when not
    // connected. Every id gets one reply(): the engine's, or, if the link drops first, a failure with
    // the code "disconnected". Replies come in any order.
    Q_INVOKABLE QString send(const QVariantMap &command);

public slots:
    // Back to full screen (it can fire twice in a row): connected, ask for the status again; not
    // connected, try now, and a background refusal's back-off starts over.
    void resume();

signals:
    void connectedChanged();
    void downChanged();
    void reply(QString id, bool ok, QVariant result, QString errorCode, QString errorMessage);
    // The engine's events, and one made-up: "status" (fields = the status result), asked for after
    // connecting and by resume().
    void event(QString name, QVariantMap data);

private slots:
    void attempt();
    void socketConnected();
    void readLines();
    void socketError();
    void lost();
    void wentDown();
    void startReplied();

private:
    void startEngine();
    void writeLine(const QByteArray &json);
    void handleLine(const QByteArray &line);
    void scheduleAttempt();
    void askStatus();

    QTcpSocket m_socket;
    QTimer m_retry;
    QTimer m_downTimer;
    QElapsedTimer m_began;
    QElapsedTimer m_invokedAt;
    bb::system::InvokeManager *m_invoker;
    QString m_token;
    bool m_authed;
    bool m_down;
    int m_seq;
    int m_invokeGap;
    QString m_statusId;
    QSet<QString> m_pending; // requests sent and not answered yet
};

#endif
