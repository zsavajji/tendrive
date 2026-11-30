# OneDrive

आप Microsoft अकाउंट से Microsoft Azure (Microsoft Entra ID) में ऐप रजिस्टर करते हैं। ऐप रजिस्टर करना मुफ़्त है,
लेकिन Microsoft पहले एक Azure अकाउंट माँगता है।

| | |
| --- | --- |
| **कहाँ** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **समय** | लगभग 15 मिनट, पहली बार ज़्यादा, अगर आपको Azure अकाउंट बनाना पड़े |
| **रीडायरेक्ट URL** | `http://localhost:53682/`, प्लैटफ़ॉर्म **Web** |
| **आपको मिलता है** | `1a2b3c4d-…` जैसा Application (client) ID (36 अक्षर), और लगभग 40 अक्षरों की गुप्त Value |

## 1. एक Azure अकाउंट

[portal.azure.com](https://portal.azure.com/) खोलें और अपने Microsoft अकाउंट से साइन इन करें (जो आपके OneDrive वाला हो, वह सबसे आसान है)।
अगर पोर्टल खुल जाए, तो चरण 2 पर जाएँ।

अगर यह साइन-अप करने को कहे, तो उसी Microsoft अकाउंट से [मुफ़्त Azure अकाउंट](https://azure.microsoft.com/free/) बनाएँ।
Microsoft फ़ोन नंबर, पते और क्रेडिट कार्ड से आपकी पहचान जाँचता है; ऐप रजिस्ट्रेशन मुफ़्त हैं और उनके लिए कुछ चार्ज नहीं होता।

## 2. ऐप रजिस्टर करें

1. पोर्टल के सर्च बार में `App registrations` लिखकर उसे खोलें (या सीधे
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade) खोलें)।
2. **New registration** छुएँ।
3. **Name:** `Tendrive`।
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*। यही वह विकल्प है जो निजी OneDrive को साइन इन करने देता है;
   शब्द थोड़े अलग हो सकते हैं, लेकिन यह वही चुनाव है जिसमें *personal Microsoft accounts* (निजी Microsoft अकाउंट) का नाम हो।
5. **Redirect URI:** पहले खाने में **Web** चुनें; दूसरे में `http://localhost:53682/` टाइप करें। इसे पेस्ट करने की जगह टाइप करें,
   ताकि कोई स्पेस साथ न आ जाए।
6. **Register** छुएँ।

ऐप का **Overview** खुलेगा। **Application (client) ID** कॉपी करें: वही क्लाइंट ID है। (उसके नीचे वाला *Directory (tenant) ID* या *Object ID* नहीं।)

## 3. क्लाइंट सीक्रेट बनाएँ

1. ऐप के बाएँ मेनू में **Certificates & secrets** (सर्टिफ़िकेट और सीक्रेट), **Client secrets** टैब खोलें, और **New client secret** छुएँ।
2. **Description:** `Tendrive`। **Expires:** जो सबसे लंबा विकल्प मिले (24 महीने)। **Add** छुएँ।
3. नई पंक्ति में एक **Value** और एक **Secret ID** है। **Value** अभी कॉपी करें: वही क्लाइंट सीक्रेट है, और पेज छोड़ते ही पोर्टल उसे छिपा देता है।

::: warning Value, Secret ID नहीं
दोनों एक जैसे दिखते हैं। Secret ID गलत वाला है: तब साइन-इन `AADSTS7000215` के साथ फ़ेल होता है।
:::

## 4. इसे अपनी फ़ाइलों का एक्सेस दें

1. बाएँ मेनू में **API permissions** खोलें और **Add a permission** छुएँ।
2. **Microsoft Graph** चुनें, फिर **Delegated permissions**।
3. सर्च बॉक्स से इनमें से हर एक खोजें और टिक करें:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (नए ऐप में पहले से होता है)।
4. **Add permissions** छुएँ। सूची उन सबको *Delegated* प्रकार के साथ दिखाती है।

## 5. Tendrive में

1. नीचे की ओर स्वाइप करें, **सेटिंग्स → OAuth कुंजियाँ → OneDrive**। क्लाइंट ID और सीक्रेट की Value पेस्ट करें, **सहेजें**।
2. **सेवा जोड़ें → OneDrive**। File Manager ऐसे सोर्स को मना कर देता है जिसका नाम "OneDrive" से शुरू होता हो, इसलिए Tendrive
   `MyOneDrive` सुझाता है। **जोड़ें** छुएँ।
3. अपने Microsoft अकाउंट से साइन इन करें। Microsoft बताता है कि *Tendrive* क्या माँग रहा है, और आपके ऐप पर *unverified* (असत्यापित) लिखा होता है:
   यह आपका अपना ऐप है। **Accept** छुएँ।
4. पेज पर **Signed in** लिखा आता है। Tendrive में लौट आएँ।

## इसे चालू रखना

सीक्रेट आपके चुने हुए समय (अधिकतम 24 महीने) बाद एक्सपायर हो जाता है। तब साइन-इन `AADSTS7000222` के साथ फ़ेल होता है।
नया सीक्रेट बनाएँ (चरण 3), उसे Tendrive में सहेजें, और हर OneDrive अकाउंट पर **फिर से साइन इन करें** चुनें।

## समस्या निवारण

| आप क्या देखते हैं | क्या करें |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | आपने Secret ID कॉपी किया, या Value का सिर्फ़ एक हिस्सा। नया सीक्रेट बनाएँ और उसकी **Value** कॉपी करें। |
| `AADSTS50011` (redirect URI mismatch) | **Authentication** में **Web** प्लैटफ़ॉर्म पर ठीक `http://localhost:53682/` होना चाहिए। |
| `AADSTS700025` (public client) | रीडायरेक्ट URL *Mobile and desktop applications* में जोड़ा गया था। उसे वहाँ से हटाकर **Web** में जोड़ें, या Tendrive में सीक्रेट साफ़ करें और सिर्फ़ क्लाइंट ID सहेजें। |
| `userAudience` या *not enabled for consumers*, या `AADSTS50020` | समर्थित अकाउंट प्रकार निजी अकाउंट को बाहर रखते हैं। चरण 2.4 के चुनाव के साथ नया रजिस्ट्रेशन बनाएँ। |
| *Need admin approval* | ऑफ़िस या स्कूल का अकाउंट, जिसकी संस्था असत्यापित ऐप ब्लॉक करती है। उसके एडमिनिस्ट्रेटर से ऐप मंज़ूर करने को कहें, या उस संस्था की अपनी डायरेक्टरी में इसे रजिस्टर करें। |
| `AADSTS7000222` (सीक्रेट एक्सपायर हो गया) | ऊपर *इसे चालू रखना* देखें। |
