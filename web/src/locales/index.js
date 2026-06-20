import { createI18n } from 'vue-i18n'
import en from './en.js'
import zh from './zh.js'
import de from './de.js'
import ja from './ja.js'
import ko from './ko.js'

const messages = { en, zh, de, ja, ko }

const savedLocale = localStorage.getItem('locale') || 'en'

const i18n = createI18n({
  legacy: false,
  locale: savedLocale,
  fallbackLocale: 'en',
  messages
})

export default i18n

export const locales = [
  { code: 'en', name: 'English' },
  { code: 'zh', name: '中文' },
  { code: 'de', name: 'Deutsch' },
  { code: 'ja', name: '日本語' },
  { code: 'ko', name: '한국어' }
]
