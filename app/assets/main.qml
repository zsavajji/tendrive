import bb.cascades 1.4
import bb.system 1.2
import "hub.js" as Hub
import "services.js" as Services
import "errors.js" as Errors

// The first page and the stack: every other page is made when it is pushed and destroyed when it is
// popped. The UI is driven by the engine's replies and events (hub.js), never by a timer.
NavigationPane {
    id: nav
    // The sign-in page on the stack, if any: it ends when the reply of the command waiting for the sign-in comes.
    property variant signinPage: null
    property string engineLine: ""
    // The engine has a passphrase and does not have it yet: it lists nothing, so the File Manager's
    // sources must not follow its (empty) list.
    property bool locked: false
    property bool unlocking: false
    // What the browser list was made for.
    property variant browserKeys: []
    property string browserUrl: ""
    // The accounts whose cache waits for the answer of the stop dialog.
    property variant stopNames: []
    // The sources a sync added or removed while the File Manager's cloud service runs.
    property variant restartNames: []
    property bool restartAsked: false // a rename syncs twice (old name gone, new one in): ask once

    // The application menu: Settings (the menu's own entry) and About. Where a NavigationPane takes it is
    // unverified on a phone; the docs' example puts Menu.definition on a Page.
    Menu.definition: MenuDefinition {
        settingsAction: SettingsActionItem {
            onTriggered: {
                nav.openFromMenu("settings");
            }
        }
        actions: [
            // The guide on GitHub Pages (site/), in the phone's language, in the app the user picks (as LinkRow).
            ActionItem {
                title: qsTr("Guide")
                imageSource: "asset:///images/ic_browser.png"
                onTriggered: {
                    source.findBrowsers(Services.guideUrl("introduction"), true);
                }
            },
            ActionItem {
                title: qsTr("About")
                imageSource: "asset:///images/ic_info.png"
                onTriggered: {
                    nav.openFromMenu("about");
                }
            }
        ]
    }

    function say(text) {
        toast.body = text;
        toast.show();
    }

    // The answer to source.measureCache goes to the pages through Hub (they subscribe and unsubscribe), so no
    // signal of `source` is ever connected to a page.
    function cacheMeasured(name, bytes) {
        Hub.emit("cache", { name: name, bytes: bytes });
    }

    // The answer to source.findBrowsers (asked by the sign-in page, a link or the Guide menu): kept here, not on the
    // page, because the page may be gone by now and this object lives on. None: the phone's Browser; one: it;
    // several: ask, the last choice selected.
    function offerBrowsers(targets, url) {
        if (targets.length == 0) {
            source.openBrowser(url);
            return;
        }
        if (targets.length == 1) {
            source.openWith(targets[0].key, url);
            return;
        }
        var keys = [];
        var last = source.lastBrowser();
        browserList.clearList();
        for (var i = 0; i < targets.length; i ++) {
            keys.push(targets[i].key);
            browserList.appendItem(targets[i].label, true, targets[i].key == last);
        }
        nav.browserKeys = keys;
        nav.browserUrl = url;
        browserList.show();
    }

    // The third refusal in a row (source.stopOffered): ask before stopping the File Manager's service.
    function offerStop(names) {
        nav.stopNames = names;
        stopDialog.show();
    }

    // A sync changed the set of sources while the File Manager's service runs (source.restartOffered): it reads
    // the list only when it starts.
    function offerRestart(names) {
        if (nav.restartAsked) {
            return;
        }
        nav.restartAsked = true;
        nav.restartNames = names;
        restartDialog.body = qsTr("The File Manager reads the list of sources only when its cloud service starts. To show the change (%1) it has to restart. Open File Manager windows on these sources will close.").arg(names.join(", "));
        restartDialog.show();
    }

    function pageFor(kind) {
        switch (kind) {
        case "add":
            return addDef;
        case "form":
            return formDef;
        case "question":
            return questionDef;
        case "account":
            return accountDef;
        case "signin":
            return signinDef;
        case "servicekey":
            return serviceKeyDef;
        case "settings":
            return settingsDef;
        case "passphrase":
            return passphraseDef;
        }
        return aboutDef;
    }

    // Makes the page of this kind, gives it its properties and pushes it. With replaceSignin, the sign-in
    // page under it leaves the stack (the command it waited for has asked a question).
    function openPage(kind, props, replaceSignin) {
        var def = nav.pageFor(kind);
        var page = def.createObject();
        if (!page) {
            nav.say(def.errorMessage());
            return null;
        }
        page.objectName = kind;
        for (var key in props) {
            page[key] = props[key];
        }
        if (page.setup) {
            page.setup();
        }
        var under = nav.signinPage;
        nav.push(page);
        if (replaceSignin && under) {
            nav.signinPage = null;
            under.closing = true;
            nav.remove(under);
            under.destroy();
        }
        return page;
    }

    // The application menu (swipe down from the top) is there on every page: a page of this kind already on
    // top is not pushed again.
    function openFromMenu(kind) {
        if (nav.top && nav.top.objectName == kind) {
            return;
        }
        nav.openPage(kind, {}, false);
    }

    function showSignin(name, url) {
        if (nav.signinPage) {
            nav.signinPage.signinUrl = url;
            return;
        }
        nav.signinPage = nav.openPage("signin", { accountName: name, signinUrl: url }, false);
    }

    function goHome() {
        if (nav.signinPage) {
            nav.signinPage.closing = true;
            nav.signinPage = null;
        }
        nav.navigateTo(home);
    }

    function popTop() {
        nav.pop();
    }

    // The answer to remote.create, remote.answer or remote.signin, for every page that sends one.
    function step(ok, result, code, message, name) {
        if (!ok) {
            var under = nav.signinPage;
            if (under) {
                nav.signinPage = null;
                under.closing = true;
                nav.pop();
            }
            if (code != "rclone" && code != "timeout") {
                // A name taken or reserved, busy, locked...: the user is in the app, a toast is enough.
                if (code != "cancelled") {
                    nav.say(Errors.errorText(code, message));
                }
            } else {
                // From the provider, while the user was in the browser: a dialog stays until read.
                var hint = Errors.signinHint(code, message);
                signinFailedDialog.body = (hint != "" ? hint + "\n\n" : "") + qsTr("Details: %1").arg(message);
                signinFailedDialog.show();
            }
            return;
        }
        if (result.done) {
            nav.goHome();
            nav.say(qsTr("%1 is ready.").arg(name));
        } else {
            nav.openPage("question", { accountName: name, question: result.question }, true);
        }
    }

    function setEnabled(name, on) {
        Hub.call({ cmd: "remote.set", name: name, enabled: on }, function (ok, result, code, message) {
            if (ok) {
                Hub.applyRemote(result);
            } else {
                nav.say(Errors.errorText(code, message));
                nav.refill();
            }
        });
    }

    // Moves an account one place up (delta -1) or down (+1); the engine's `remotes` event refills the list.
    function moveAccount(name, delta) {
        var names = Hub.names();
        var from = names.indexOf(name);
        var to = from + delta;
        if (from < 0 || to < 0 || to >= names.length) {
            return;
        }
        names[from] = names[to];
        names[to] = name;
        Hub.call({ cmd: "remote.order", names: names }, function (ok, result, code, message) {
            if (!ok) {
                nav.say(Errors.errorText(code, message));
            }
        });
    }

    function accountRow(remote) {
        var service = Services.byType(remote.type);
        return {
            kind: "account",
            name: remote.name,
            enabled: remote.enabled,
            // Starting (on, not serving yet, no error): the switch waits, so a start is not cut short.
            // With Tendrive off nothing starts.
            starting: source.master && remote.enabled && !remote.serving && remote.error == "",
            icon: service ? service.icon : "",
            detail: (service ? service.title : remote.type) + " · " + Errors.stateText(remote, source.master)
        };
    }

    function uploadRow(upload) {
        return { kind: "upload", id: upload.id, name: upload.file, detail: Errors.uploadText(upload) + " · " + upload.name };
    }

    // The list: the accounts, then the uploads when there are any.
    function refill() {
        var rows = [];
        for (var i = 0; i < Hub.remotes.length; i++) {
            rows.push(nav.accountRow(Hub.remotes[i]));
        }
        if (Hub.uploads.length > 0) {
            rows.push({ kind: "header", name: qsTr("Uploads") });
            for (var j = 0; j < Hub.uploads.length; j++) {
                rows.push(nav.uploadRow(Hub.uploads[j]));
            }
        }
        model.clear();
        model.append(rows);
        nav.locked = Hub.info.locked;
        empty.text = Hub.remotes.length == 0 && link.connected && !nav.locked ? qsTr("No service yet. Choose Add service.") : "";
        // The File Manager's sources follow the enabled accounts, but not the empty list of a locked engine.
        if (!Hub.info.locked) {
            source.update(Hub.remotes, Hub.info.secret);
        }
    }

    function vaultChanged() {
        nav.locked = Hub.info.locked;
        if (nav.locked) {
            empty.text = "";
        }
    }

    function unlock(passphrase) {
        nav.unlocking = true;
        Hub.call({ cmd: "vault.unlock", passphrase: passphrase }, function (ok, result, code, message) {
            nav.unlocking = false;
            if (!ok) {
                nav.say(Errors.errorText(code, message));
            }
        });
    }

    function uploadChanged(upload) {
        for (var i = 0; i < model.size(); i++) {
            var row = model.value(i);
            if (row.kind == "upload" && row.id == upload.id) {
                model.replace(i, nav.uploadRow(upload));
                return;
            }
        }
        nav.refill();
    }

    function statusChanged(data) {
        nav.engineLine = qsTr("Engine %1, rclone %2").arg(data.version).arg(data.rclone);
    }

    onPopTransitionEnded: {
        if (page.isSignin && nav.signinPage == page) {
            // Back from the sign-in page: the waiting command ends with "cancelled".
            nav.signinPage = null;
            Hub.call({ cmd: "signin.cancel" }, null);
        }
        if (page.cleanup) {
            page.cleanup();
        }
        page.destroy();
    }

    onNavigateToTransitionEnded: {
        for (var i = 0; i < pages.length; i++) {
            if (!pages[i] || typeof pages[i].destroy != "function") {
                continue; // already gone (removed from the stack before this transition ended)
            }
            if (pages[i].cleanup) {
                pages[i].cleanup();
            }
            pages[i].destroy();
        }
    }

    onCreationCompleted: {
        Hub.init(link);
        Hub.ops = { open: nav.openPage, step: nav.step, home: nav.goHome, pop: nav.popTop, say: nav.say };
        Hub.on("status", nav.statusChanged);
        Hub.on("remotes", nav.refill);
        Hub.on("vault", nav.vaultChanged);
        Hub.on("upload", nav.uploadChanged);
        Hub.on("signin", function (data) {
            nav.showSignin(data.name, data.url);
        });
        source.masterChanged.connect(nav.refill); // the accounts' state reads Off or not
        source.outcome.connect(nav.say);
        source.cacheMeasured.connect(nav.cacheMeasured);
        source.browsersFound.connect(nav.offerBrowsers);
        source.stopOffered.connect(nav.offerStop);
        source.restartOffered.connect(nav.offerRestart);
    }

    Page {
        id: home
        // Fixed bars: no hiding while the list or page scrolls.
        actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
        titleBar: TitleBar {
            scrollBehavior: TitleBarScrollBehavior.Sticky
            title: "Tendrive"
        }
        actions: [
            ActionItem {
                title: qsTr("Add service")
                imageSource: "asset:///images/ic_add.png"
                enabled: !nav.locked
                ActionBar.placement: ActionBarPlacement.Signature
                onTriggered: {
                    nav.openPage("add", {}, false);
                }
            },
            ActionItem {
                title: qsTr("Free up space")
                imageSource: "asset:///images/ic_clear.png"
                enabled: !source.busy
                ActionBar.placement: ActionBarPlacement.InOverflow
                onTriggered: {
                    source.freeSpace();
                }
            }
        ]
        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            Container {
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1.5)
                bottomPadding: ui.du(1)
                Label {
                    text: qsTr("Enabled")
                    verticalAlignment: VerticalAlignment.Center
                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                }
                ToggleButton {
                    verticalAlignment: VerticalAlignment.Center
                    enabled: source.rootAvailable && link.connected
                    checked: source.master
                    onCheckedChanged: {
                        if (checked != source.master) {
                            source.setMaster(checked);
                        }
                    }
                }
            }
            Container {
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                Label {
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                    text: !source.rootAvailable ? qsTr("Root is not available: Tendrive needs AutoRoot v4 with root enabled.") :
                        (link.connected && !source.master ? qsTr("Off: your accounts are not in the File Manager, and nothing runs in the background once you close Tendrive.") :
                        link.connected ? nav.engineLine : (link.down ? qsTr("The engine is not running.") : qsTr("Starting the engine...")))
                }
            }
            Container {
                visible: link.down
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                Button {
                    text: qsTr("Try again")
                    horizontalAlignment: HorizontalAlignment.Center
                    onClicked: {
                        link.retry();
                    }
                }
            }
            Container {
                visible: nav.locked
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                Label {
                    text: qsTr("Tendrive is locked")
                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                }
                Button {
                    text: qsTr("Unlock")
                    horizontalAlignment: HorizontalAlignment.Center
                    enabled: !nav.unlocking
                    onClicked: {
                        unlockPrompt.show();
                    }
                }
            }
            Divider {
            }
            Label {
                id: empty
                visible: text != "" // an empty Label still takes a line above the list
                multiline: true
                horizontalAlignment: HorizontalAlignment.Center
                textStyle.color: Color.create("#969696")
            }
            ListView {
                id: list
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill
                layoutProperties: StackLayoutProperties {
                    spaceQuota: 1
                }
                dataModel: ArrayDataModel {
                    id: model
                }
                function itemType(data, indexPath) {
                    return data.kind;
                }
                function toggled(name, on) {
                    nav.setEnabled(name, on);
                }
                function moved(name, delta) {
                    nav.moveAccount(name, delta);
                }
                listItemComponents: [
                    ListItemComponent {
                        type: "account"
                        Container {
                            id: accountItem
                            contextActions: [
                                ActionSet {
                                    ActionItem {
                                        title: qsTr("Move up")
                                        imageSource: "asset:///images/ic_up.png"
                                        onTriggered: {
                                            accountItem.ListItem.view.moved(ListItemData.name, -1);
                                        }
                                    }
                                    ActionItem {
                                        title: qsTr("Move down")
                                        imageSource: "asset:///images/ic_down.png"
                                        onTriggered: {
                                            accountItem.ListItem.view.moved(ListItemData.name, 1);
                                        }
                                    }
                                }
                            ]
                            layout: StackLayout {
                                orientation: LayoutOrientation.LeftToRight
                            }
                            leftPadding: ui.du(2)
                            rightPadding: ui.du(2)
                            topPadding: ui.du(1.5)
                            bottomPadding: ui.du(1.5)
                            ImageView {
                                imageSource: ListItemData.icon
                                preferredWidth: ui.du(6)
                                preferredHeight: ui.du(6)
                                scalingMethod: ScalingMethod.AspectFit
                                loadEffect: ImageViewLoadEffect.None
                                verticalAlignment: VerticalAlignment.Center
                                rightMargin: ui.du(2)
                            }
                            Container {
                                verticalAlignment: VerticalAlignment.Center
                                layoutProperties: StackLayoutProperties {
                                    spaceQuota: 1
                                }
                                Label {
                                    text: ListItemData.name
                                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                                    bottomMargin: 0
                                }
                                Label {
                                    text: ListItemData.detail
                                    textStyle.base: SystemDefaults.TextStyles.SmallText
                                    textStyle.color: Color.create("#969696")
                                    topMargin: 0
                                }
                            }
                            ToggleButton {
                                id: rowToggle
                                verticalAlignment: VerticalAlignment.Center
                                enabled: !ListItemData.starting
                                checked: ListItemData.enabled
                                onCheckedChanged: {
                                    if (checked != ListItemData.enabled) {
                                        accountItem.ListItem.view.toggled(ListItemData.name, checked);
                                    }
                                }
                            }
                        }
                    },
                    ListItemComponent {
                        type: "header"
                        Header {
                            title: ListItemData.name
                        }
                    },
                    ListItemComponent {
                        type: "upload"
                        Container {
                            leftPadding: ui.du(2)
                            rightPadding: ui.du(2)
                            topPadding: ui.du(1)
                            bottomPadding: ui.du(1)
                            Label {
                                text: ListItemData.name
                                bottomMargin: 0
                            }
                            Label {
                                text: ListItemData.detail
                                textStyle.base: SystemDefaults.TextStyles.SmallText
                                textStyle.color: Color.create("#969696")
                                topMargin: 0
                            }
                        }
                    }
                ]
                onTriggered: {
                    var row = model.data(indexPath);
                    if (row.kind == "account") {
                        nav.openPage("account", { accountName: row.name }, false);
                    }
                }
            }
        }
    }

    attachedObjects: [
        ComponentDefinition {
            id: addDef
            source: "AddServicePage.qml"
        },
        ComponentDefinition {
            id: formDef
            source: "ServiceFormPage.qml"
        },
        ComponentDefinition {
            id: questionDef
            source: "QuestionPage.qml"
        },
        ComponentDefinition {
            id: accountDef
            source: "AccountPage.qml"
        },
        ComponentDefinition {
            id: signinDef
            source: "SignInPage.qml"
        },
        ComponentDefinition {
            id: aboutDef
            source: "AboutPage.qml"
        },
        ComponentDefinition {
            id: settingsDef
            source: "SettingsPage.qml"
        },
        ComponentDefinition {
            id: serviceKeyDef
            source: "ServiceKeyPage.qml"
        },
        ComponentDefinition {
            id: passphraseDef
            source: "PassphrasePage.qml"
        },
        SystemPrompt {
            id: unlockPrompt
            title: qsTr("Unlock Tendrive")
            body: qsTr("Enter your passphrase.")
            inputField.inputMode: SystemUiInputMode.Password
            confirmButton.label: qsTr("Unlock")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    nav.unlock(unlockPrompt.inputFieldTextEntry());
                }
            }
        },
        SystemListDialog {
            id: browserList
            title: qsTr("Open with")
            confirmButton.label: qsTr("Open")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection && browserList.selectedIndices.length > 0) {
                    source.openWith(nav.browserKeys[browserList.selectedIndices[0]], nav.browserUrl);
                }
            }
        },
        SystemDialog {
            id: stopDialog
            title: qsTr("Stop the File Manager's cloud service?")
            body: qsTr("It keeps running and holds the cache. Tendrive can stop it (the system starts it again when you next open a source) and then clear the cache. Files you saved to these sources in the File Manager that have not finished uploading will be lost.")
            confirmButton.label: qsTr("Stop and clear")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    source.stopAndFree(nav.stopNames);
                }
            }
        },
        SystemDialog {
            id: restartDialog
            title: qsTr("Restart the File Manager's cloud service?")
            confirmButton.label: qsTr("Restart")
            cancelButton.label: qsTr("Later")
            onFinished: {
                nav.restartAsked = false;
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    source.restartTodtm();
                }
            }
        },
        SystemDialog {
            id: signinFailedDialog
            title: qsTr("Sign-in failed")
            confirmButton.label: qsTr("OK")
            cancelButton.label: ""
        },
        SystemToast {
            id: toast
            autoUpdateEnabled: true
        }
    ]
}
