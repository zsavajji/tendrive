#ifndef SHARE_H
#define SHARE_H

#include <bb/system/CardDoneMessage>
#include <bb/system/InvokeManager>
#include <bb/system/InvokeRequest>
#include <QObject>
#include <QStringList>

// What the Share menu handed to the card (bb.action.SHARE): the files, as paths on the phone, and the
// way to end the card. The card process outlives a share: cardPooled() clears it for the next one.
class Share : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QStringList files READ files NOTIFY filesChanged)
public:
    explicit Share(bb::system::InvokeManager *manager, QObject *parent = 0);

    QStringList files() const { return m_files; }
    // Tells the parent app the card is finished; the uploads go on in the engine.
    Q_INVOKABLE void done();

signals:
    void filesChanged();
    // The card goes off screen: the pages must go back to their first state.
    void pooled();

private slots:
    void invoked(const bb::system::InvokeRequest &request);
    void cardPooled(const bb::system::CardDoneMessage &message);

private:
    bb::system::InvokeManager *m_manager;
    QStringList m_files;
};

#endif
