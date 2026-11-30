# Google Drive

आप अपने Google अकाउंट से Google Cloud कंसोल में ऐप रजिस्टर करते हैं, Google के **Personal** मोड में: सिर्फ़ आपके अपने अकाउंट के लिए एक ऐप। यह मुफ़्त है, Google इसकी समीक्षा नहीं करता, और साइन-इन की मियाद ख़त्म नहीं होती।

| | |
| --- | --- |
| **कहाँ** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (Google Cloud कंसोल) |
| **समय** | लगभग 5 मिनट |
| **रीडायरेक्ट URL** | कुछ रजिस्टर करने की ज़रूरत नहीं |
| **आपको मिलता है** | `.apps.googleusercontent.com` पर ख़त्म होने वाला Client ID, और `GOCSPX-` से शुरू होने वाला Client secret |

::: info एक Google अकाउंट
Personal ऐप सिर्फ़ उसी Google अकाउंट को अंदर आने देता है जिसने उसे बनाया; कोई और अकाउंट `client_user_mismatch` के साथ ठुकरा दिया जाता है।
इसे उसी अकाउंट से साइन इन रहकर बनाएँ जिसका Drive आप Tendrive में चाहते हैं।
:::

## 1. ऐप बनाएँ

1. [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) खोलें,
   जो Personal मोड के लिए Google का ऑनबोर्डिंग पेज है, और उस Google अकाउंट से साइन इन करें जिसका Drive आप Tendrive में चाहते हैं।
   अगर यह पहली बार है तो शर्तें मान लें।
2. जो पूछे वह भरें (ऐप का नाम `Tendrive`, आपका ईमेल) और पुष्टि करें। यह एक ही बार में प्रोजेक्ट बनाता है, ऐप सेट करता है और OAuth क्लाइंट बना देता है।
3. जो **Client ID** और **Client secret** यह दिखाए, उसे अभी कॉपी कर लें: Google सीक्रेट **सिर्फ़ यही एक बार** दिखाता है
   और बाद में सिर्फ़ उसके आख़िरी चार अक्षर रखता है।

## 2. Google Drive API चालू करें

1. [Google Drive API का पेज](https://console.cloud.google.com/apis/library/drive.googleapis.com) खोलें।
2. जाँच लें कि ऊपर जिस प्रोजेक्ट का नाम है वह वही है जो Personal मोड ने अभी बनाया (बदलने के लिए प्रोजेक्ट पिकर खोलें)।
3. **Enable** छुएँ। पेज API के ब्योरे पर बदल जाएगा, जिसमें **Disable API** बटन होगा: इसका मतलब है कि यह चालू है।

## 3. Tendrive में

1. नीचे की ओर स्वाइप करें, **सेटिंग्स → OAuth कुंजियाँ → Google Drive**। क्लाइंट ID और क्लाइंट सीक्रेट पेस्ट करें, **सहेजें**।
2. **सेवा जोड़ें → Google Drive → जोड़ें**। ब्राउज़र में Google का साइन-इन खुलेगा।
3. वह अकाउंट चुनें जिसने ऐप बनाया।
4. Google बताता है कि Tendrive क्या माँग रहा है: अपनी Google Drive फ़ाइलों के एक्सेस की अनुमति दें और **Continue** छुएँ।
5. पेज पर **Signed in** लिखा आता है। Tendrive में लौट आएँ: अकाउंट में **My Drive** और **Shared with me** दिखेंगे।

::: tip सीक्रेट खो गया?
ऐप के प्रोजेक्ट में [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) खोलें, क्लाइंट खोलें, **Add secret** छुएँ, नया सीक्रेट कॉपी करें और उसे Tendrive में सहेजें। फिर पुराने को बंद करके मिटा दें।
:::

## समस्या निवारण

| आप क्या देखते हैं | क्या करें |
| --- | --- |
| `client_user_mismatch` | आपने ऐप बनाने वाले अकाउंट से अलग किसी दूसरे Google अकाउंट से साइन इन किया। साइन-इन पर वही अकाउंट चुनें। |
| `invalid_client` | Client ID या सीक्रेट गलत पेस्ट हुआ, या सीक्रेट मिटा दिया गया। नया सीक्रेट बनाएँ (ऊपर का सुझाव)। |
| `Google Drive API has not been used in project … or it is disabled` | ऐप के प्रोजेक्ट में API चालू नहीं है। वह प्रोजेक्ट चुनकर चरण 2 करें। |
| Personal मोड नहीं दिखाया जाता, या पेज किसी संगठन के बारे में पूछता है | अकाउंट किसी Google Workspace संगठन का है जिसका एडमिन ऐप्स पर रोक लगाता है। उनसे पूछें, या निजी Google अकाउंट इस्तेमाल करें। |
