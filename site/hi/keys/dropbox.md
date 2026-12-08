# Dropbox

आप अपने Dropbox अकाउंट से Dropbox App Console में ऐप रजिस्टर करते हैं। यह मुफ़्त है और अपने इस्तेमाल के लिए किसी समीक्षा की ज़रूरत नहीं।

| | |
| --- | --- |
| **कहाँ** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **समय** | लगभग 5 मिनट |
| **रीडायरेक्ट URL** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **आपको मिलता है** | एक App key, 15 अक्षर की। (उसके बगल का App secret ज़रूरी नहीं है।) |

## 1. ऐप बनाएँ

1. [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) खोलें और अपने Dropbox अकाउंट से साइन इन करें।
2. **Choose an API:** **Scoped access** (पेज के कुछ संस्करणों में यह *Dropbox API* दिखता है)।
3. **Choose the type of access you need:** **Full Dropbox**। (*App folder* से Tendrive को सिर्फ़ एक फ़ोल्डर दिखेगा।)
4. **Name your app:** नाम पूरे Dropbox में साझा होते हैं, इसलिए इसे अपना बनाएँ: `Tendrive-aapkanaam`। अगर वह लिया जा चुका हो,
   तो कुछ जोड़ दें।
5. अगर कहा जाए तो सहमति पर टिक करें और **Create app** छुएँ। ऐप का पेज **Settings** टैब पर खुलता है।

## 2. अनुमतियाँ

**Permissions** टैब खोलें और इन पर टिक करें:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Dropbox इनके साथ `files.metadata.read` और `sharing.read` पर खुद टिक कर देता है। नीचे **Submit** छुएँ।

::: warning साइन इन करने से पहले
Dropbox वही अनुमतियाँ देता है जो साइन इन करने के पल पर टिक की हुई थीं। अगर आप उन्हें बाद में बदलें, तो Tendrive में अकाउंट पर
**फिर से साइन इन करें** चुनें।
:::

## 3. रीडायरेक्ट URL, पब्लिक क्लाइंट और कुंजियाँ

1. **Settings** टैब पर लौटकर **OAuth 2 → Redirect URIs** खोजें। `http://localhost:53682/` टाइप करें और **Add** छुएँ।
   यह खाने के ऊपर सूची में दिखेगा।
2. उसी **OAuth 2** सेक्शन में **Allow public clients** को **Allow** पर सेट करें। Tendrive PKCE से साइन इन करता है,
   जिसे यही स्विच नियंत्रित करता है: **Disallow** होने पर Dropbox साइन इन को मना कर देता है।
3. उसी टैब पर **App key** ही क्लाइंट ID है: Tendrive को सिर्फ़ यही मान चाहिए। उसके नीचे का **App secret** जहाँ है वहीं
   रह सकता है: PKCE के साथ साइन इन उसके बिना हो जाता है।

## 4. Tendrive में

1. नीचे की ओर स्वाइप करें, **सेटिंग्स → OAuth कुंजियाँ → Dropbox**। App key को **क्लाइंट ID** में पेस्ट करें,
   **क्लाइंट सीक्रेट** खाली छोड़ें और **सहेजें** छुएँ।
2. **सेवा जोड़ें → Dropbox**। File Manager ऐसे सोर्स को मना कर देता है जिसका नाम "Dropbox" से शुरू होता हो, इसलिए Tendrive
   `MyDropbox` सुझाता है। **जोड़ें** छुएँ।
3. Dropbox में साइन इन करें। यह आपके ऐप का नाम और वह जो माँग रहा है, दिखाता है: **Allow** छुएँ।
4. पेज पर **Signed in** लिखा आता है। Tendrive में लौट आएँ।

## जानने लायक

नया ऐप *development* स्थिति में होता है, जिसमें मालिक और अधिकतम 500 यूज़र हो सकते हैं: यहाँ आप अकेले हैं। कुछ भी एक्सपायर नहीं होता;
production के लिए आवेदन करने की ज़रूरत नहीं।

## समस्या निवारण

| आप क्या देखते हैं | क्या करें |
| --- | --- |
| `Invalid redirect_uri` | Redirect URIs की सूची में ठीक `http://localhost:53682/` होना चाहिए, `http`, `localhost` और आख़िरी स्लैश के साथ। |
| Dropbox साइन इन मना कर देता है और Redirect URIs की सूची सही है | **OAuth 2 → Allow public clients** का **Allow** होना ज़रूरी है (चरण 3)। इसे बदलें, फिर **फिर से साइन इन करें**। |
| `invalid_client` या *Invalid client_id* | App key गलत पेस्ट हुआ। उसे **Settings** से दोबारा कॉपी करें। अगर आपने App secret भी सहेजा है, तो वही कारण हो सकता है: **साफ़ करें** छुएँ, फिर सिर्फ़ App key सहेजें। (सीक्रेट का खाना खाली हो तो पहले से सहेजा सीक्रेट बना रहता है।) |
| अकाउंट चलता है, लेकिन अपलोड या नाम बदलना `missing_scope` के साथ फ़ेल होता है | कोई अनुमति टिक नहीं की गई थी या सबमिट नहीं हुई। चरण 2 की सूची पर टिक करें, **Submit**, फिर **फिर से साइन इन करें**। |
| अकाउंट में सिर्फ़ एक फ़ोल्डर दिखता है | ऐप *App folder* एक्सेस के साथ बना था। **Full Dropbox** के साथ नया ऐप बनाएँ। |
