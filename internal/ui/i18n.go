package ui

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const (
	languageEnglish = "en"
	languageTurkish = "tr"
)

// language is the active UI language and clock12 the active clock format.
// They only change on the Fyne main thread, together with a rebuild of
// every open view.
var (
	language = languageEnglish
	clock12  bool
)

// T translates an English UI string into the active language. English text is
// the key, so a missing translation falls back to English.
func T(text string) string {
	if language == languageTurkish {
		if translated, ok := turkish[text]; ok {
			return translated
		}
	}
	if label, ok := english[text]; ok {
		return label
	}
	return text
}

// upper capitalizes text with the active language's rules (Turkish İ).
func upper(text string) string {
	if language == languageTurkish {
		return strings.ToUpperSpecial(unicode.TurkishCase, text)
	}
	return strings.ToUpper(text)
}

// english holds labels whose keys are not themselves the English text.
var english = map[string]string{
	"Shut down (noun)":          "Shutdown",
	"Restart (noun)":            "Restart",
	"Sleep (noun)":              "Sleep",
	"Shut down (doing)":         "Shutting down",
	"Restart (doing)":           "Restarting",
	"Sleep (doing)":             "Going to sleep",
	"Shut down canceled":        "Shutdown canceled",
	"Restart canceled":          "Restart canceled",
	"Sleep canceled":            "Sleep canceled",
	"Shut down canceled detail": "Your computer won't shut down.",
	"Restart canceled detail":   "Your computer won't restart.",
	"Sleep canceled detail":     "Your computer won't go to sleep.",
	"Shut down scheduled":       "Shutdown scheduled",
	"Shut down starts soon":     "Shutdown starts soon",
}

// Tf translates a format string and fills it in.
func Tf(format string, args ...any) string { return fmt.Sprintf(T(format), args...) }

var turkish = map[string]string{
	// Title bar and tray
	"Widget":                               "Widget",
	"About":                                "Hakkında",
	"Settings":                             "Ayarlar",
	"Minimize to system tray":              "Sistem tepsisine küçült",
	"Quit and cancel any scheduled action": "Çık ve zamanlanmış işlemi iptal et",
	"Show Imperk":                          "Imperk'i göster",
	"Quit":                                 "Çık",
	"Imperk · Widget":                      "Imperk · Widget",

	// Actions
	"Power action":            "Güç işlemi",
	"Shut down":               "Kapat",
	"Restart":                 "Yeniden başlat",
	"Sleep":                   "Uyku",
	"Power off this computer": "Bilgisayarı kapatır",
	"Reboot this computer":    "Sistemi yeniden açar",
	"Keep your session open":  "Oturumunuz açık kalır",
	"Schedule shutdown":       "Kapatmayı zamanla",
	"Schedule restart":        "Yeniden başlatmayı zamanla",
	"Schedule sleep":          "Uykuyu zamanla",
	"%s, selected":            "%s, seçili",

	// Scheduling
	"After a delay":                     "Süre sonunda",
	"At a clock time":                   "Belirli saatte",
	"Hours":                             "Saat",
	"Minutes":                           "Dakika",
	"Seconds":                           "Saniye",
	"Decrease %s":                       "%s azalt",
	"Increase %s":                       "%s artır",
	"Runs around":                       "Tahmini zaman",
	"Choose a delay greater than zero.": "Sıfırdan büyük bir süre seçin.",

	"15 min":    "15 dk",
	"30 min":    "30 dk",
	"1 h":       "1 sa",
	"2 h":       "2 sa",
	"Once":      "Bir kez",
	"Every day": "Her gün",
	"Weekdays":  "Hafta içi",

	// Snooze, repeat, and warnings
	"+10 min":                   "+10 dk",
	"Snooze 10 minutes":         "10 dakika ertele",
	"Skip this run":             "Bu seferi atla",
	"Repeats every day.":        "Her gün tekrarlanır.",
	"Repeats Monday to Friday.": "Pazartesiden cumaya tekrarlanır.",
	"%s in %d minutes":          "%s: %d dakika kaldı",
	"%s in 1 minute":            "%s: 1 dakika kaldı",
	"Save your work. Open Imperk to snooze or cancel.":               "Çalışmanızı kaydedin. Ertelemek veya iptal etmek için Imperk'i açın.",
	"The scheduled action did not run":                               "Zamanlanan işlem çalışmadı",
	"Start with the computer":                                        "Bilgisayarla birlikte aç",
	"Opens in the system tray, so repeating schedules keep working.": "Sistem tepsisinde açılır; tekrarlayan zamanlamalar çalışmaya devam eder.",
	"Warn before it runs":                                            "İşlemden önce uyar",
	"Notifies you 5 minutes and 1 minute before.":                    "5 dakika ve 1 dakika kala bildirim gönderir.",

	// Countdown
	"Timer scheduled":       "Zamanlayıcı kuruldu",
	"TIME REMAINING":        "KALAN SÜRE",
	"Scheduled for":         "Zamanlanan saat",
	"Cancel timer":          "Zamanlayıcıyı iptal et",
	"Shut down scheduled":   "Kapatma zamanlandı",
	"Restart scheduled":     "Yeniden başlatma zamanlandı",
	"Sleep scheduled":       "Uyku zamanlandı",
	"Shut down starts soon": "Kapatma birazdan başlıyor",
	"Restart starts soon":   "Yeniden başlatma başlıyor",
	"Sleep starts soon":     "Uyku birazdan başlıyor",
	"The action will start when the timer reaches zero.": "Sayaç sıfıra ulaştığında işlem başlar.",
	"Less than 10 seconds left. You can still cancel.":   "10 saniyeden az kaldı. Hâlâ iptal edebilirsiniz.",

	// Compact widget
	"Ready":          "Hazır",
	"Soon":           "Birazdan",
	"Started":        "Başladı",
	"Unavailable":    "Başarısız",
	"Open full view": "Tam görünümü aç",

	// About
	"About Imperk": "Imperk Hakkında",
	"Close About":  "Hakkında penceresini kapat",
	"Version %s · Developed by Berk Semerci":                                    "Sürüm %s · Geliştiren: Berk Semerci",
	"Schedule a shutdown, restart, or sleep. Follow it in the compact widget.":  "Kapatma, yeniden başlatma veya uyku zamanlayın. Widget'tan takip edin.",
	"Built with Go, Fyne, and Codnect":                                          "Go, Fyne ve Codnect ile geliştirildi",
	"Codnect on GitHub":                                                         "GitHub'da Codnect",
	"Procyon runs the app, Chrono schedules actions, and Logy handles logging.": "Procyon uygulamayı çalıştırır, Chrono işlemleri zamanlar, Logy kayıt tutar.",
	"Licenses": "Lisanslar",
	"Imperk: GNU GPL 3.0. Fyne: BSD 3-Clause.":   "Imperk: GNU GPL 3.0. Fyne: BSD 3-Clause.",
	"Procyon and Logy: Apache 2.0. Chrono: MIT.": "Procyon ve Logy: Apache 2.0. Chrono: MIT.",
	"Support on Buy Me a Coffee":                 "Buy Me a Coffee ile destek olun",

	// Redesign
	"Shut down (noun)":                      "Kapatma",
	"Restart (noun)":                        "Yeniden başlatma",
	"Sleep (noun)":                          "Uyku",
	"Shut down (doing)":                     "Kapatılıyor",
	"Restart (doing)":                       "Yeniden başlatılıyor",
	"Sleep (doing)":                         "Uykuya geçiliyor",
	"Shut down canceled":                    "Kapatma iptal edildi",
	"Restart canceled":                      "Yeniden başlatma iptal edildi",
	"Sleep canceled":                        "Uyku iptal edildi",
	"Shut down canceled detail":             "Bilgisayarınız kapatılmayacak.",
	"Restart canceled detail":               "Bilgisayarınız yeniden başlatılmayacak.",
	"Sleep canceled detail":                 "Bilgisayarınız uyku moduna geçmeyecek.",
	"Returning to the main screen…":         "Ana ekrana dönülüyor…",
	"Local time":                            "Yerel saat",
	"AM":                                    "ÖÖ",
	"PM":                                    "ÖS",
	"General":                               "Genel",
	"Time format":                           "Saat biçimi",
	"System":                                "Sistem",
	"24 h":                                  "24 sa",
	"12 h":                                  "12 sa",
	"System uses your computer's setting":   "Sistem: bilgisayarın ayarını kullanır",
	"When a timer starts":                   "Sayaç başlayınca",
	"Show the countdown here":               "Geri sayımın gösterileceği yer",
	"Big screen":                            "Büyük ekran",
	"Check GitHub for a newer version.":     "GitHub'da yeni sürüm olup olmadığına bakın.",
	"Typefaces: Space Grotesk and Manrope.": "Yazı tipleri: Space Grotesk ve Manrope.",
	"Space Grotesk and Manrope: SIL Open Font License 1.1.": "Space Grotesk ve Manrope: SIL Open Font License 1.1.",

	// Settings
	"Close Settings":                  "Ayarları kapat",
	"Appearance":                      "Görünüm",
	"Dark":                            "Koyu",
	"Light":                           "Açık",
	"Language":                        "Dil",
	"Updates":                         "Güncellemeler",
	"Version %s":                      "Sürüm %s",
	"Check now":                       "Şimdi denetle",
	"Checking…":                       "Denetleniyor…",
	"You have the latest version.":    "En güncel sürümü kullanıyorsunuz.",
	"Version %s is available.":        "%s sürümü yayımlandı.",
	"Download":                        "İndir",
	"Could not check for updates.":    "Güncellemeler denetlenemedi.",
	"Check for updates automatically": "Güncellemeleri otomatik denetle",
	"Check automatically":             "Otomatik denetle",
	"Looks for a new version when the app opens and once a day.": "Uygulama açılırken ve günde bir kez yeni sürüm olup olmadığına bakar.",
	"Install":                       "Yükle",
	"Installing…":                   "Yükleniyor…",
	"Downloading version %s…":       "%s sürümü indiriliyor…",
	"Could not install the update.": "Güncelleme yüklenemedi.",
	"Version %s is ready. Cancel the timer to install it.": "%s sürümü hazır. Yüklemek için zamanlayıcıyı iptal edin.",
	"Imperk %s is available. Open Settings to install it.": "Imperk %s yayımlandı. Yüklemek için Ayarlar'ı açın.",
	"Power":                         "Güç",
	"Force close open apps":         "Açık uygulamaları zorla kapat",
	"Not available on this system.": "Bu sistemde kullanılamaz.",
	"Update available":              "Güncelleme var",
	"Imperk %s is available. Open Settings to download it.":                                                              "Imperk %s yayımlandı. İndirmek için Ayarlar'ı açın.",
	"On shutdown or restart, apps that are still running are closed without waiting. Unsaved work in them will be lost.": "Kapatma veya yeniden başlatmada çalışan uygulamalar beklenmeden kapatılır. Kaydedilmemiş çalışmalar kaybolur.",

	// Errors from the timer and power services
	"Enter a delay greater than zero.":                                        "Sıfırdan büyük bir süre girin.",
	"Dry-run mode is on (IMPERK_DRY_RUN=1), so the power action was not run.": "Deneme modu açık (IMPERK_DRY_RUN=1), bu yüzden güç işlemi çalıştırılmadı.",
}

var powerFailure = regexp.MustCompile(`^The system could not start the (shutdown|restart|sleep) \((.*)\)\. Check that your account is allowed to do this\.$`)

var turkishActionNouns = map[string]string{"shutdown": "kapatma", "restart": "yeniden başlatma", "sleep": "uyku"}

// translateError translates messages produced by the timer and power
// services, which stay in English in logs.
func translateError(message string) string {
	if language != languageTurkish {
		return message
	}
	if match := powerFailure.FindStringSubmatch(message); match != nil {
		return fmt.Sprintf("Sistem %s işlemini başlatamadı (%s). Hesabınızın bu işleme izni olduğunu kontrol edin.",
			turkishActionNouns[match[1]], match[2])
	}
	return T(message)
}

var (
	turkishDays   = [...]string{"Paz", "Pzt", "Sal", "Çar", "Per", "Cum", "Cmt"}
	turkishMonths = [...]string{"Oca", "Şub", "Mar", "Nis", "May", "Haz", "Tem", "Ağu", "Eyl", "Eki", "Kas", "Ara"}
)

// formatTarget formats a scheduled time, such as "Mon, Jan 2 · 22:00" or,
// with the 12-hour clock, "Mon, Jan 2 · 10:00 PM".
func formatTarget(value time.Time) string {
	clock := value.Format("15:04")
	if clock12 {
		period := T("AM")
		if value.Hour() >= 12 {
			period = T("PM")
		}
		clock = fmt.Sprintf("%d:%02d %s", to12Hour(value.Hour()), value.Minute(), period)
	}
	if language == languageTurkish {
		return fmt.Sprintf("%s, %d %s · %s", turkishDays[value.Weekday()], value.Day(), turkishMonths[value.Month()-1], clock)
	}
	return value.Format("Mon, Jan 2") + " · " + clock
}
