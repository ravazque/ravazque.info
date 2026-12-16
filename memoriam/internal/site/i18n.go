package site

import (
	"net/http"
	"strings"
)

const langCookie = "__Host-memoriam_lang"

// lang: the switch's cookie, else Spanish (as the awards).
func lang(r *http.Request) string {
	if c, err := r.Cookie(langCookie); err == nil && c.Value == "en" {
		return "en"
	}
	return "es"
}

func (s *Server) setLang(w http.ResponseWriter, r *http.Request) {
	l := r.PathValue("l")
	if l == "en" || l == "es" {
		s.cookie(w, langCookie, l, 365*24*3600)
	}
	to := "/"
	if ref := r.Header.Get("Referer"); strings.HasPrefix(ref, s.C.BaseURL+"/") {
		to = strings.TrimPrefix(ref, s.C.BaseURL)
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// texts: the pages' (templates take them as .L) and the crawl's (memoriam.js reads the "js" ones from the page).
var texts = map[string]map[string]string{
	"es": {
		"far":         "Hace no tanto, en un campus no muy lejano…",
		"lead":        "Para quienes el blackhole se llevó por delante, desde el primer kickoff.",
		"refused":     "Solo pueden entrar estudiantes, transcenders y alumni de 42 Madrid Fundación Telefónica.",
		"signin_err":  "No se pudo entrar con 42. Inténtalo otra vez.",
		"signin":      "Entrar con 42",
		"dev":         "dev: entrar sin 42",
		"door_note":   "Solo para la comunidad de 42 Madrid, con las mismas reglas que ravazque.info. No guarda nada de ti: solo una cookie firmada con tu login durante 7 días.",
		"privacy":     "Privacidad",
		"made_by":     "Hecho por",
		"repo":        "Código fuente",
		"independent": "Proyecto independiente: no afiliado a 42.",
		"other":       "English",
		"pick":        "Qué mostrar",
		"search":      "Buscar persona",
		"search_ph":   "Nombre o login",
		"speed":       "Velocidad",
		"pause":       "Pausa",
		"again":       "Desde el principio",
		"logout":      "Salir",
		"stage":       "Créditos: arrastra arriba o abajo, rueda o flechas; espacio pausa",
		"empty":       "Aún no hay lista: se lee de 42 una vez al día. Vuelve en unos minutos.",
		"back":        "← Volver",
		"pol_show_t":  "Qué muestra",
		"pol_show":    "La lista de estudiantes de 42 Madrid cuyo Cursus terminó sin acabarlo (el blackhole): nombre y primer apellido, login, foto pequeña de 42, el día del kickoff y el día en que terminó su Cursus. Sale de la API de 42 una vez al día: es lo que cualquier estudiante ya ve en la intra. Nunca se muestran cuentas borradas ni de staff.",
		"pol_who_t":   "Quién lo ve",
		"pol_who":     "Solo quien entra con 42 y cumple las reglas de ravazque.info: estudiantes, transcenders y alumni de 42 Madrid. La página no se indexa en buscadores.",
		"pol_you_t":   "Qué se guarda de ti",
		"pol_you":     "Nada en el servidor. Al entrar, tu token de 42 se usa una vez para saber quién eres y se descarta; una cookie firmada guarda tu login 7 días (o hasta que pulses Salir). Otra de 10 minutos protege el inicio de sesión y otra guarda tu idioma.",
		"pol_out_t":   "Salir de la lista",
		"pol_out":     "Si apareces y no quieres, escribe a %s con tu login: se te quita de la lista en cuanto se lee de nuevo, y tu foto guardada se borra.",
		"pol_42":      "Proyecto independiente, hecho con la API de 42: no lo gestiona, autoriza ni respalda 42.",
		"js_last":     "Últimos 12 meses",
		"js_all":      "Desde el inicio",
		"js_by":       "Por kickoff",
		"js_kickoff":  "Kickoff",
		"js_fell":     "cayó",
		"js_person":   "persona",
		"js_people":   "personas",
		"js_found":    "Búsqueda",
		"js_text":     "Llegaron a 42 Madrid Fundación Telefónica con ganas de comerse el Cursus. Entre exámenes, evaluaciones y noches peleando con la Norminette, cruzaron el horizonte de sucesos antes de terminar el Common Core. Estos créditos son para ellos: que nadie los olvide.",
		"js_none":     "Nadie por aquí. El blackhole no se ha llevado a nadie… todavía.",
		"js_end":      "Que la Norminette os acompañe.",
		"js_continue": "Seguir",
		"js_pause":    "Pausa",
	},
	"en": {
		"far":         "Not so long ago, on a campus not so far away…",
		"lead":        "For everyone the black hole swallowed, since the very first kickoff.",
		"refused":     "Only students, transcenders and alumni of 42 Madrid Fundación Telefónica can come in.",
		"signin_err":  "Signing in with 42 failed. Please try again.",
		"signin":      "Sign in with 42",
		"dev":         "dev: sign in without 42",
		"door_note":   "Only for the 42 Madrid community, under ravazque.info's rules. Nothing about you is kept: only a signed cookie with your login for 7 days.",
		"privacy":     "Privacy",
		"made_by":     "Made by",
		"repo":        "Source code",
		"independent": "An independent project: not affiliated with 42.",
		"other":       "Español",
		"pick":        "What to show",
		"search":      "Find someone",
		"search_ph":   "Name or login",
		"speed":       "Speed",
		"pause":       "Pause",
		"again":       "From the start",
		"logout":      "Sign out",
		"stage":       "Credits: drag up or down, wheel or arrows; space pauses",
		"empty":       "No list yet: it is read from 42 once a day. Come back in a few minutes.",
		"back":        "← Back",
		"pol_show_t":  "What it shows",
		"pol_show":    "The list of 42 Madrid's students whose Cursus ended unfinished (the black hole): first name and first surname, login, small 42 photo, kickoff day and the day their Cursus ended. It comes from the 42 API once a day: what any student already sees on the intra. Deleted and staff accounts never show.",
		"pol_who_t":   "Who sees it",
		"pol_who":     "Only those who sign in with 42 and pass ravazque.info's rules: 42 Madrid's students, transcenders and alumni. Search engines are asked not to index it.",
		"pol_you_t":   "What is kept about you",
		"pol_you":     "Nothing on the server. When you sign in, your 42 token is used once to know who you are and dropped; a signed cookie keeps your login for 7 days (or until you sign out). Another one, for 10 minutes, protects the sign-in, and another keeps your language.",
		"pol_out_t":   "Leaving the list",
		"pol_out":     "If you are on it and would rather not be, write to %s with your login: you are taken off at the next read, and your stored photo is deleted.",
		"pol_42":      "An independent project built on the 42 API: not run, authorized or endorsed by 42.",
		"js_last":     "Last 12 months",
		"js_all":      "Since the start",
		"js_by":       "By kickoff",
		"js_kickoff":  "Kickoff",
		"js_fell":     "fell",
		"js_person":   "person",
		"js_people":   "people",
		"js_found":    "Search",
		"js_text":     "They came to 42 Madrid Fundación Telefónica ready to take on the Cursus. Between exams, evaluations and long nights fighting the Norminette, they crossed the event horizon before finishing the Common Core. These credits are for them: may no one forget.",
		"js_none":     "Nobody here. The black hole hasn't taken anyone… yet.",
		"js_end":      "May the Norminette be with you.",
		"js_continue": "Continue",
		"js_pause":    "Pause",
	},
}

// jsTexts: the crawl's texts, without their "js_" prefix.
func jsTexts(l string) map[string]string {
	out := map[string]string{}
	for k, v := range texts[l] {
		if after, ok := strings.CutPrefix(k, "js_"); ok {
			out[after] = v
		}
	}
	return out
}
