package app

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

// Settings come from the environment (the root .env through docker compose).
type Settings struct {
	BaseURL                     string
	FTUID, FTSecret             string // the one 42 app that signs users in, in production and in dev
	FTUID2, FTSecret2           string // more 42 apps, optional: app-token requests are spread over all of them
	FTUID3, FTSecret3           string
	FTNext, FTNext2, FTNext3    string // FT_SECRET_NEXT…: each app's rotated secret, tried when 42 refuses the current one
	SessionSecret               string
	AwardsURL                   string // AWARDS_URL: the awards' site, whose /announce.json feeds the notice; empty = no notice
	CooldownS, CacheS, SessionS int
	InsecureCookies             bool // tests only
	ContactEmail, IssuesURL     string
	ControllerName              string
	OptoutLogins                []string // students who asked to be left out of every report
	ConsentLog                  string   // where acceptances of the privacy policy are kept
	CampusStats                 string   // the campus statistics' last count (totals only), kept across restarts
	CampusWait                  bool     // CAMPUS_WAIT: with no count kept, wait for Monday's rather than count at start-up (make production asks)
	CursusOnly                  bool     // main: the campus count covers the Cursus alone (no Piscine, no pool), no campus headcount read
	HolyGraph                   string   // the holy graph the owner drew in the editor (empty file: the one built in)
	ReportsDir                  string   // the analysed reports, encrypted, a week from their last use (empty: memory only)
	VisitorsLog                 string   // who signed in, first and last time, for the owner's Server stats (empty: memory only)
	VisitorsSeed                []string // logins that came before that record existed: taken once, while it has no file
	DevProfiles                 string   // make dev only: globs of saved reports served at once, /dev/login as their owners
	OwnerLogin                  string   // the one login that may publish to the GitHub Pages site
	GithubToken, GithubRepo     string
	GithubBranch                string
	Addr                        string
}

type App struct{ UID, Secret, Next string }

// OAuth is the app that signs users in; it comes first in Apps.
func (s Settings) OAuth() App { return App{s.FTUID, s.FTSecret, s.FTNext} }

// Apps are the 42 apps that answer app-token requests.
func (s Settings) Apps() []App {
	out := []App{s.OAuth()}
	for _, a := range []App{{s.FTUID2, s.FTSecret2, s.FTNext2}, {s.FTUID3, s.FTSecret3, s.FTNext3}} {
		if a.UID != "" && a.Secret != "" {
			out = append(out, a)
		}
	}
	return out
}

// Check refuses to run with a short SESSION_SECRET (it keys the HMACs) or without a contact and a controller.
func (s Settings) Check() error {
	if len(s.SessionSecret) < 32 {
		return errors.New("SESSION_SECRET must be at least 32 characters (openssl rand -hex 32)")
	}
	if s.ContactEmail == "" {
		return errors.New("CONTACT_EMAIL must be set: the privacy page names who to contact")
	}
	if s.ControllerName == "" {
		return errors.New("CONTROLLER_NAME must be set: the privacy page names the data controller")
	}
	if u, err := url.Parse(s.BaseURL); s.DevProfiles != "" && (err != nil || u.Scheme != "https" || u.Hostname() != "localhost") {
		return errors.New("DEV_PROFILES signs anyone in without 42: it only runs on https://localhost")
	}
	return nil
}

func SettingsFromEnv() Settings {
	env := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	var optout []string
	for _, x := range strings.Split(os.Getenv("OPTOUT_LOGINS"), ",") {
		if x = strings.ToLower(strings.TrimSpace(x)); x != "" {
			optout = append(optout, x)
		}
	}
	return Settings{
		BaseURL: strings.TrimRight(env("BASE_URL", "https://localhost"), "/"),
		FTUID:   os.Getenv("FT_UID"), FTSecret: os.Getenv("FT_SECRET"),
		FTUID2: os.Getenv("FT_UID_2"), FTSecret2: os.Getenv("FT_SECRET_2"),
		FTUID3: os.Getenv("FT_UID_3"), FTSecret3: os.Getenv("FT_SECRET_3"),
		FTNext: os.Getenv("FT_SECRET_NEXT"), FTNext2: os.Getenv("FT_SECRET_2_NEXT"), FTNext3: os.Getenv("FT_SECRET_3_NEXT"),
		SessionSecret: os.Getenv("SESSION_SECRET"), AwardsURL: strings.TrimRight(os.Getenv("AWARDS_URL"), "/"),
		CooldownS: 3600, CacheS: 3600, SessionS: 604_800,
		ContactEmail: os.Getenv("CONTACT_EMAIL"), IssuesURL: os.Getenv("ISSUES_URL"), ControllerName: os.Getenv("CONTROLLER_NAME"),
		OptoutLogins: optout, ConsentLog: os.Getenv("CONSENT_LOG"), VisitorsLog: os.Getenv("VISITORS_LOG"), ReportsDir: os.Getenv("REPORTS_DIR"), CampusStats: os.Getenv("CAMPUS_STATS"), CampusWait: os.Getenv("CAMPUS_WAIT") != "", HolyGraph: os.Getenv("HOLYGRAPH_FILE"), VisitorsSeed: strings.FieldsFunc(os.Getenv("VISITORS_SEED"), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }), DevProfiles: os.Getenv("DEV_PROFILES"),
		OwnerLogin: os.Getenv("OWNER_LOGIN"), GithubToken: os.Getenv("GITHUB_TOKEN"), GithubRepo: os.Getenv("GITHUB_REPO"),
		GithubBranch: env("GITHUB_BRANCH", "main"), Addr: env("ADDR", ":8000"),
	}
}
