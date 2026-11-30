# Box

आप अपने Box अकाउंट से Box Developer Console में ऐप रजिस्टर करते हैं। यह मुफ़्त है।

| | |
| --- | --- |
| **कहाँ** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **समय** | लगभग 5 मिनट |
| **रीडायरेक्ट URL** | `http://127.0.0.1:53682/` |
| **आपको मिलता है** | एक Client ID और एक Client Secret, दोनों 32 अक्षर के |

## 1. ऐप बनाएँ

1. [Developer Console](https://app.box.com/developers/console) खोलें और अपने Box अकाउंट से साइन इन करें। पहली बार डेवलपर की शर्तें
   मानने को कहा जा सकता है।
2. **Create New App** छुएँ (या कंसोल के संस्करण के हिसाब से **New App**, या **My Apps → Create New App**)।
3. ऐप का प्रकार: **Custom App** (नए कंसोल में इसे **User** कहते हैं)।
4. **App name:** `Tendrive`। अगर **Purpose** पूछे, तो **Automation** चुनें। **Next**।
5. **Authentication method:** **User Authentication (OAuth 2.0)**। *Server Authentication* (JWT या Client Credentials) नहीं:
   उनसे टिकाऊ साइन-इन नहीं मिलता, और यह चुनाव बाद में बदला नहीं जा सकता।
6. **Create App** छुएँ। ऐप **Configuration** टैब पर खुलता है।

## 2. इसे कॉन्फ़िगर करें

**Configuration** टैब पर:

1. **OAuth 2.0 Credentials:** **Client ID** दिखा हुआ है; **Client Secret** के लिए **Fetch Client Secret** छुएँ (या उसके बगल का कॉपी बटन)।
   दोनों संभालकर रखें।
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`। इस पते के लिए सादा `http` चलता है; आख़िरी स्लैश रखें,
   और सिर्फ़ यही एक URI रखें।
3. **Application Scopes:** **Read all files and folders stored in Box** और
   **Write all files and folders stored in Box** पर टिक करें।
4. ऊपर दाईं ओर **Save Changes** छुएँ।

## 3. Tendrive में

1. नीचे की ओर स्वाइप करें, **सेटिंग्स → OAuth कुंजियाँ → Box**। क्लाइंट ID और क्लाइंट सीक्रेट पेस्ट करें, **सहेजें**।
2. **सेवा जोड़ें → Box**। File Manager ऐसे सोर्स को मना कर देता है जिसका नाम "Box" से शुरू होता हो, इसलिए Tendrive `MyBox` सुझाता है।
   **जोड़ें** छुएँ।
3. Box में साइन इन करें। यह **Grant access to Box** करने को कहेगा: उसे छुएँ।
4. पेज पर **Signed in** लिखा आता है। Tendrive में लौट आएँ।

## समस्या निवारण

| आप क्या देखते हैं | क्या करें |
| --- | --- |
| `redirect_uri_mismatch` या `insecure_redirect_uri` | रीडायरेक्ट URI ठीक `http://127.0.0.1:53682/` होना चाहिए: `https` नहीं, `localhost` नहीं। इसे सुधारें और **Save Changes** करें। |
| `redirect_uri_missing` | एक से ज़्यादा रीडायरेक्ट URI कॉन्फ़िगर हैं। सिर्फ़ `http://127.0.0.1:53682/` रखें। |
| `invalid_client` | Client ID या सीक्रेट गलत पेस्ट हुआ। उन्हें **Configuration** से दोबारा कॉपी करें। |
| *This app is not authorized by your enterprise* | कंपनी का Box अकाउंट, जिसका एडमिनिस्ट्रेटर ऐप सीमित करता है। उससे Admin Console में इसे चालू करने को कहें। |
| अपलोड किसी अनुमति की गड़बड़ी से फ़ेल होते हैं | **Write all files and folders** पर टिक नहीं था या सहेजा नहीं गया। टिक करें, **Save Changes**, फिर **फिर से साइन इन करें**। |
