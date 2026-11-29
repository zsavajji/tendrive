#include "Share.h"

#include <bb/data/JsonDataAccess>
#include <QFileInfo>
#include <QUrl>
#include <QVariantList>
#include <QVariantMap>

using namespace bb::system;

// The invocation that started the card arrives through the same signal, once the event loop runs:
// main() makes this before exec().
Share::Share(InvokeManager *manager, QObject *parent)
    : QObject(parent)
    , m_manager(manager)
{
    connect(manager, SIGNAL(invoked(const bb::system::InvokeRequest &)), this,
            SLOT(invoked(const bb::system::InvokeRequest &)));
    connect(manager, SIGNAL(cardPooled(const bb::system::CardDoneMessage &)), this,
            SLOT(cardPooled(const bb::system::CardDoneMessage &)));
}

void Share::invoked(const InvokeRequest &request)
{
    if (request.action() != "bb.action.SHARE")
        return;
    QStringList paths;
    if (request.mimeType().startsWith("filelist/")) {
        // The system's multi-file share: the data is a JSON array of objects with a uri (file:///...).
        bb::data::JsonDataAccess json;
        const QVariantList list = json.loadFromBuffer(request.data()).toList();
        foreach (const QVariant &item, list) {
            const QUrl uri(item.toMap().value("uri").toString());
            if (uri.scheme() == "file")
                paths << uri.toLocalFile();
        }
    } else if (request.uri().scheme() == "file") {
        paths << request.uri().toLocalFile();
    }
    // Only files that are there: the engine copies from these paths.
    m_files.clear();
    foreach (const QString &path, paths) {
        if (QFileInfo(path).isFile())
            m_files << path;
    }
    qDebug("share: %d of %d files", int(m_files.size()), int(paths.size()));
    emit filesChanged();
}

void Share::cardPooled(const CardDoneMessage &)
{
    m_files.clear();
    emit filesChanged();
    emit pooled();
}

void Share::done()
{
    CardDoneMessage message;
    message.setReason("Done");
    m_manager->sendCardDone(message);
}
