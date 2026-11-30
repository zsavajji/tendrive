import { defineConfig, type DefaultTheme } from 'vitepress'

// Published on GitHub Pages at https://zsavajji.github.io/tendrive/ (.github/workflows/pages.yml).
// The app links to keys/<type> (services.js, keysGuideUrl): keep those page names.
// Localized pages are at <lang>/keys/<type> (it, fr, pl, ru, uk, vi, hi, id).

type Labels = {
  lang: string
  label: string
  description: string
  intro: string // the introduction page
  setup: string // nav entry and sidebar group of the service pages
  keys: string // first page of the service setup: why your own keys
  yandex: string
  outline: string
  prev: string
  next: string
  updated: string
  top: string
  menu: string
  appearance: string
  light: string
  dark: string
  langMenu: string
  search: string
  noResults: string
  reset: string
  back: string
  details: string
  select: string
  navigate: string
  close: string
}

const labels: Record<string, Labels> = {
  root: {
    lang: 'en', label: 'English',
    description: 'Cloud storage in the BlackBerry 10 File Manager',
    intro: 'Introduction', setup: 'Service setup', keys: 'Your own keys', yandex: 'Yandex Disk',
    outline: 'On this page', prev: 'Previous page', next: 'Next page', updated: 'Last updated',
    top: 'Return to top', menu: 'Menu', appearance: 'Appearance',
    light: 'Switch to light theme', dark: 'Switch to dark theme', langMenu: 'Change language',
    search: 'Search', noResults: 'No results for', reset: 'Clear search', back: 'Close search',
    details: 'Display detailed list', select: 'to select', navigate: 'to navigate', close: 'to close',
  },
  it: {
    lang: 'it', label: 'Italiano',
    description: 'Il tuo cloud nel File Manager di BlackBerry 10',
    intro: 'Introduzione', setup: 'Configurazione dei servizi', keys: 'Le tue chiavi', yandex: 'Yandex Disk',
    outline: 'In questa pagina', prev: 'Pagina precedente', next: 'Pagina successiva', updated: 'Ultimo aggiornamento',
    top: 'Torna su', menu: 'Menu', appearance: 'Aspetto',
    light: 'Passa al tema chiaro', dark: 'Passa al tema scuro', langMenu: 'Cambia lingua',
    search: 'Cerca', noResults: 'Nessun risultato per', reset: 'Cancella la ricerca', back: 'Chiudi la ricerca',
    details: 'Mostra l’elenco dettagliato', select: 'per selezionare', navigate: 'per spostarti', close: 'per chiudere',
  },
  fr: {
    lang: 'fr', label: 'Français',
    description: 'Votre stockage cloud dans le Gestionnaire de fichiers de BlackBerry 10',
    intro: 'Introduction', setup: 'Configuration des services', keys: 'Vos propres clés', yandex: 'Yandex Disk',
    outline: 'Sur cette page', prev: 'Page précédente', next: 'Page suivante', updated: 'Dernière mise à jour',
    top: 'Retour en haut', menu: 'Menu', appearance: 'Apparence',
    light: 'Passer au thème clair', dark: 'Passer au thème sombre', langMenu: 'Changer de langue',
    search: 'Rechercher', noResults: 'Aucun résultat pour', reset: 'Effacer la recherche', back: 'Fermer la recherche',
    details: 'Afficher la liste détaillée', select: 'pour sélectionner', navigate: 'pour naviguer', close: 'pour fermer',
  },
  pl: {
    lang: 'pl', label: 'Polski',
    description: 'Twoja chmura w File Manager na BlackBerry 10',
    intro: 'Wprowadzenie', setup: 'Konfiguracja usług', keys: 'Własne klucze', yandex: 'Yandex Disk',
    outline: 'Na tej stronie', prev: 'Poprzednia strona', next: 'Następna strona', updated: 'Ostatnia aktualizacja',
    top: 'Wróć na górę', menu: 'Menu', appearance: 'Wygląd',
    light: 'Przełącz na jasny motyw', dark: 'Przełącz na ciemny motyw', langMenu: 'Zmień język',
    search: 'Szukaj', noResults: 'Brak wyników dla', reset: 'Wyczyść wyszukiwanie', back: 'Zamknij wyszukiwanie',
    details: 'Pokaż szczegółową listę', select: 'aby wybrać', navigate: 'aby się poruszać', close: 'aby zamknąć',
  },
  ru: {
    lang: 'ru', label: 'Русский',
    description: 'Ваше облако в File Manager на BlackBerry 10',
    intro: 'Введение', setup: 'Настройка сервисов', keys: 'Свои ключи', yandex: 'Yandex Disk',
    outline: 'На этой странице', prev: 'Предыдущая страница', next: 'Следующая страница', updated: 'Последнее обновление',
    top: 'Наверх', menu: 'Меню', appearance: 'Внешний вид',
    light: 'Включить светлую тему', dark: 'Включить тёмную тему', langMenu: 'Сменить язык',
    search: 'Поиск', noResults: 'Нет результатов для', reset: 'Очистить поиск', back: 'Закрыть поиск',
    details: 'Показать подробный список', select: 'выбрать', navigate: 'перемещаться', close: 'закрыть',
  },
  uk: {
    lang: 'uk', label: 'Українська',
    description: 'Ваша хмара у File Manager на BlackBerry 10',
    intro: 'Вступ', setup: 'Налаштування сервісів', keys: 'Власні ключі', yandex: 'Yandex Disk',
    outline: 'На цій сторінці', prev: 'Попередня сторінка', next: 'Наступна сторінка', updated: 'Останнє оновлення',
    top: 'Нагору', menu: 'Меню', appearance: 'Вигляд',
    light: 'Увімкнути світлу тему', dark: 'Увімкнути темну тему', langMenu: 'Змінити мову',
    search: 'Пошук', noResults: 'Немає результатів для', reset: 'Очистити пошук', back: 'Закрити пошук',
    details: 'Показати докладний список', select: 'вибрати', navigate: 'переходити', close: 'закрити',
  },
  vi: {
    lang: 'vi', label: 'Tiếng Việt',
    description: 'Kho lưu trữ đám mây trong File Manager của BlackBerry 10',
    intro: 'Giới thiệu', setup: 'Thiết lập dịch vụ', keys: 'Khóa của riêng bạn', yandex: 'Yandex Disk',
    outline: 'Trên trang này', prev: 'Trang trước', next: 'Trang sau', updated: 'Cập nhật lần cuối',
    top: 'Lên đầu trang', menu: 'Menu', appearance: 'Giao diện',
    light: 'Chuyển sang giao diện sáng', dark: 'Chuyển sang giao diện tối', langMenu: 'Đổi ngôn ngữ',
    search: 'Tìm kiếm', noResults: 'Không có kết quả cho', reset: 'Xóa tìm kiếm', back: 'Đóng tìm kiếm',
    details: 'Hiện danh sách chi tiết', select: 'để chọn', navigate: 'để di chuyển', close: 'để đóng',
  },
  hi: {
    lang: 'hi', label: 'हिन्दी',
    description: 'BlackBerry 10 के File Manager में आपका क्लाउड स्टोरेज',
    intro: 'परिचय', setup: 'सेवा सेटअप', keys: 'आपकी अपनी कुंजियाँ', yandex: 'Yandex Disk',
    outline: 'इस पेज पर', prev: 'पिछला पेज', next: 'अगला पेज', updated: 'आखिरी अपडेट',
    top: 'ऊपर जाएँ', menu: 'मेनू', appearance: 'रूप',
    light: 'हल्की थीम चुनें', dark: 'गहरी थीम चुनें', langMenu: 'भाषा बदलें',
    search: 'खोजें', noResults: 'इसके लिए कोई नतीजा नहीं', reset: 'खोज साफ़ करें', back: 'खोज बंद करें',
    details: 'ब्योरे वाली सूची दिखाएँ', select: 'चुनने के लिए', navigate: 'आगे बढ़ने के लिए', close: 'बंद करने के लिए',
  },
  id: {
    lang: 'id', label: 'Bahasa Indonesia',
    description: 'Penyimpanan cloud Anda di File Manager BlackBerry 10',
    intro: 'Pengantar', setup: 'Penyiapan layanan', keys: 'Kunci Anda sendiri', yandex: 'Yandex Disk',
    outline: 'Di halaman ini', prev: 'Halaman sebelumnya', next: 'Halaman berikutnya', updated: 'Terakhir diperbarui',
    top: 'Kembali ke atas', menu: 'Menu', appearance: 'Tampilan',
    light: 'Beralih ke tema terang', dark: 'Beralih ke tema gelap', langMenu: 'Ganti bahasa',
    search: 'Cari', noResults: 'Tidak ada hasil untuk', reset: 'Hapus pencarian', back: 'Tutup pencarian',
    details: 'Tampilkan daftar rinci', select: 'untuk memilih', navigate: 'untuk berpindah', close: 'untuk menutup',
  },
}

// Nav, sidebar and the theme's own UI strings for one locale. `p` is '' for English, '/it' for Italian...
function theme(p: string, l: Labels): DefaultTheme.Config {
  return {
    nav: [
      { text: l.intro, link: `${p}/introduction` },
      { text: l.setup, link: `${p}/keys/` },
    ],
    sidebar: [
      {
        text: 'Tendrive',
        items: [{ text: l.intro, link: `${p}/introduction` }],
      },
      {
        text: l.setup,
        items: [
          { text: l.keys, link: `${p}/keys/` },
          { text: 'Google Drive', link: `${p}/keys/drive` },
          { text: 'OneDrive', link: `${p}/keys/onedrive` },
          { text: 'Dropbox', link: `${p}/keys/dropbox` },
          { text: 'Box', link: `${p}/keys/box` },
          { text: l.yandex, link: `${p}/keys/yandex` },
        ],
      },
    ],
    outline: { label: l.outline },
    docFooter: { prev: l.prev, next: l.next },
    lastUpdated: { text: l.updated },
    returnToTopLabel: l.top,
    sidebarMenuLabel: l.menu,
    darkModeSwitchLabel: l.appearance,
    lightModeSwitchTitle: l.light,
    darkModeSwitchTitle: l.dark,
    langMenuLabel: l.langMenu,
  }
}

const locales = Object.fromEntries(
  Object.entries(labels).map(([key, l]) => [
    key,
    {
      label: l.label,
      lang: l.lang,
      title: 'Tendrive',
      description: l.description,
      themeConfig: theme(key === 'root' ? '' : `/${key}`, l),
    },
  ]),
)

const searchLocales = Object.fromEntries(
  Object.entries(labels).map(([key, l]) => [
    key,
    {
      translations: {
        button: { buttonText: l.search, buttonAriaLabel: l.search },
        modal: {
          displayDetails: l.details,
          resetButtonTitle: l.reset,
          backButtonTitle: l.back,
          noResultsText: l.noResults,
          footer: {
            selectText: l.select,
            navigateText: l.navigate,
            closeText: l.close,
          },
        },
      },
    },
  ]),
)

export default defineConfig({
  title: 'Tendrive',
  description: labels.root.description,
  base: '/tendrive/',
  cleanUrls: true,
  lastUpdated: true,
  locales,
  themeConfig: {
    socialLinks: [{ icon: 'github', link: 'https://github.com/zsavajji/tendrive' }],
    search: { provider: 'local', options: { locales: searchLocales } },
  },
})
