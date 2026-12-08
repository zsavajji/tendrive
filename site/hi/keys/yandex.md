# Yandex Disk

आप अपने Yandex अकाउंट से Yandex OAuth पर ऐप रजिस्टर करते हैं। यह मुफ़्त है और किसी समीक्षा की ज़रूरत नहीं।

| | |
| --- | --- |
| **कहाँ** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **समय** | लगभग 5 मिनट |
| **रीडायरेक्ट URL** | `http://127.0.0.1:53682/` |
| **आपको मिलता है** | एक ClientID, 32 अक्षर का। (उसके बगल का Client secret ज़रूरी नहीं है।) |

## 1. ऐप बनाएँ

1. [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) खोलें और अपनी Disk वाले Yandex अकाउंट से साइन इन करें।
2. **Service name:** `Tendrive`। (आइकन वैकल्पिक है।)
3. **Platforms:** **Web services** पर टिक करें। **Redirect URI** में `http://127.0.0.1:53682/` टाइप करें। (सुझाए गए
   *URL for debugging* को छोड़ दें।)
4. **Data access:** **Yandex.Disk REST API** खोजें और इन पर टिक करें:
   - **Read all of Yandex Disk** (`cloud_api:disk.read`)
   - **Write anywhere on Yandex Disk** (`cloud_api:disk.write`)
   - **Access information about Yandex Disk** (`cloud_api:disk.info`)

   सिर्फ़ *Access to app folder* नहीं: तब Tendrive को बस एक फ़ोल्डर दिखेगा।
5. **Email for communication:** आपका पता।
6. **Create app** छुएँ।

## 2. कुंजियाँ

ऐप का पेज **ClientID** (यानी क्लाइंट ID) और **Client secret** दिखाता है। Tendrive को सिर्फ़ ClientID चाहिए: वह
PKCE से साइन इन करता है, जो सीक्रेट के बिना चलता है। इसे दोबारा देखने के लिए आप
[oauth.yandex.com](https://oauth.yandex.com/) पर लौट सकते हैं।

## 3. Tendrive में

1. नीचे की ओर स्वाइप करें, **सेटिंग्स → OAuth कुंजियाँ → Yandex Disk**। ClientID को **क्लाइंट ID** में पेस्ट करें,
   **क्लाइंट सीक्रेट** खाली छोड़ें और **सहेजें** छुएँ।
2. **सेवा जोड़ें → Yandex Disk → जोड़ें**।
3. Yandex में साइन इन करें। यह आपके ऐप का नाम और जो एक्सेस माँग रहा है, वह दिखाता है: **Allow** छुएँ।
4. पेज पर **Signed in** लिखा आता है। Tendrive में लौट आएँ।

## समस्या निवारण

| आप क्या देखते हैं | क्या करें |
| --- | --- |
| `redirect_uri does not match` या *invalid redirect_uri* | [oauth.yandex.com](https://oauth.yandex.com/) पर ऐप बदलें: **Redirect URI** ठीक `http://127.0.0.1:53682/` होना चाहिए। |
| `invalid_client` | ClientID गलत पेस्ट हुआ, या ऐसा सीक्रेट सहेजा गया है जो उससे मेल नहीं खाता। **साफ़ करें** छुएँ, फिर सिर्फ़ ClientID सहेजें, उसे ऐप के पेज से दोबारा कॉपी करके। (सीक्रेट का खाना खाली हो तो पहले से सहेजा सीक्रेट बना रहता है।) |
| हर फ़ोल्डर *403 Forbidden* देता है | सिर्फ़ *Access to app folder* पर टिक था। ऐप बदलें, चरण 1.4 की तीनों अनुमतियों पर टिक करें, फिर **फिर से साइन इन करें**। |
