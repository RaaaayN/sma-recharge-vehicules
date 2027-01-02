// Lit les vraies données de recharge (ACN-Data, Caltech) et en tire la liste des sessions propres
// on part de l'export JSON du site  https://ev.caltech.edu/dataset et on en fait un fichier CSV nettoyé

// ACN donne l'heure d'arrivée, la durée de branchement, l'énergie livrée et l'heure de départ annoncée par l'usager.
//
// utilisation : go run ./cmd/fit -acn ../acndata_caltech_2019.json
// sources:  Lee, Li, Low, "ACN-Data: Analysis and Applications of an Open EV Charging Dataset", ACM e-Energy 2019)

package simu

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	acnTimezone   = "America/Los_Angeles" // fuseau de Caltech
	minStayH      = 0.25                  // on ignore les branchements de moins de 15 min
	maxStayH      = 24.0                  // et ceux de plus de 24 h (oublis)
	minSessionKWh = 1.0                   // on ignore les sessions qui livrent moins de 1 kWh
)

// Première ligne du fichier de sessions et ligne d'en-tête des colonnes.
const (
	sessionsComment = "# Sessions réelles d'ACN-Data (Caltech), nettoyées. Source : Lee, Li, Low, \"ACN-Data: Analysis and Applications of an Open EV Charging Dataset\", ACM e-Energy 2019.\n"
	sessionsHeader  = "arrivee_h,sejour_h,energie_kwh,sejour_prevu_h,usager"
)

// LoadReport compte ce qui a été lu et ce qui a été écarté
type LoadReport struct {
	Total     int // sessions dans le fichier
	Kept      int // sessions utilisées
	BadTime   int // horodatage absent ou illisible
	BadStay   int // durée hors de [minStayH ; maxStayH]
	LowEnergy int // énergie livrée < minSessionKWh
	Weekend   int // week-end (on ne garde que lundi à vendredi)
	Overnight int // séjour qui passe minuit (la simulation dure une journée)
}

func (r LoadReport) String() string {
	return fmt.Sprintf("sessions lues : %d, retenues : %d (écartées : %d horodatage invalide, %d durée hors bornes, %d énergie trop faible, %d week-end, %d séjours passant minuit)\n",
		r.Total, r.Kept, r.BadTime, r.BadStay, r.LowEnergy, r.Weekend, r.Overnight)
}

// acnSession est une session telle qu'elle est écrite dans l'export JSON d'ACN.
// On ne déclare que les champs utiles : le reste de l'export est ignoré.
type acnSession struct {
	ConnectionTime string  `json:"connectionTime"` // heure de branchement (UTC)
	DisconnectTime string  `json:"disconnectTime"` // heure de débranchement (UTC)
	KWhDelivered   float64 `json:"kWhDelivered"`   // énergie livrée
	UserID         string  `json:"userID"`         // numéro anonyme de l'usager (vide s'il n'est pas connu)

	// ce que l'usager a saisi dans l'application, dans l'ordre (vide s'il n'a rien saisi)
	UserInputs []struct {
		RequestedDeparture string `json:"requestedDeparture"` // heure de départ annoncée (UTC)
	} `json:"userInputs"`
}

// declaredStayH renvoie la durée de séjour annoncée en h ou 0 si rien n'a été saisi
func (s acnSession) declaredStayH(start time.Time) float64 {
	if len(s.UserInputs) == 0 {
		return 0
	}
	// on lit la première heure saisie format RFC1123)
	planned, err := time.Parse(time.RFC1123, s.UserInputs[0].RequestedDeparture)
	if err != nil {
		return 0
	}
	return planned.Sub(start).Hours()
}

// acnFile est le fichier d'export entier : un objet {"_items": [ ...les sessions... ]}.
type acnFile struct {
	Items []acnSession `json:"_items"`
}

// LoadACN lit l'export JSON d'ACN-Data et garde seulement les sessions de semaine, de durée et
// d'énergie plausibles, qui commencent et finissent le même jour
func LoadACN(path string) ([]Session, LoadReport, error) {
	var report LoadReport

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, report, err
	}
	var file acnFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, report, fmt.Errorf("lecture du JSON ACN %q : %v (téléchargement interrompu ? le fichier fait %d octets : retéléchargez-le, ou téléchargez la période en plusieurs morceaux)",
			path, err, len(raw))
	}
	if len(file.Items) == 0 {
		return nil, report, fmt.Errorf("aucune session dans %q : format inattendu (attendu : une liste _items)", path)
	}
	location, err := time.LoadLocation(acnTimezone)
	if err != nil {
		return nil, report, err
	}

	report.Total = len(file.Items)
	var sessions []Session
	for _, item := range file.Items {
		// les heures de l'export sont en UTC, au format "Mon, 02 Sep 2019 16:53:36 GMT"
		start, err1 := time.Parse(time.RFC1123, item.ConnectionTime)
		end, err2 := time.Parse(time.RFC1123, item.DisconnectTime)
		if err1 != nil || err2 != nil {
			report.BadTime++
			continue
		}
		stay := end.Sub(start).Hours()
		if stay < minStayH || stay > maxStayH {
			report.BadStay++
			continue
		}
		if item.KWhDelivered < minSessionKWh {
			report.LowEnergy++
			continue
		}

		// on passe en heure de Californie : c'est elle qui compte pour l'heure d'arrivée et le jour de la semaine
		localStart := start.In(location)
		localEnd := end.In(location)
		if localStart.Weekday() == time.Saturday || localStart.Weekday() == time.Sunday {
			report.Weekend++
			continue
		}
		if localEnd.Day() != localStart.Day() { // le séjour passe minuit : la simulation dure une journée, on l'écarte
			report.Overnight++
			continue
		}

		sessions = append(sessions, Session{
			ArrivalH:      float64(localStart.Hour()) + float64(localStart.Minute())/60 + float64(localStart.Second())/3600,
			StayH:         stay,
			EnergyKWh:     item.KWhDelivered,
			DeclaredStayH: item.declaredStayH(start),
			User:          item.UserID,
		})
	}
	report.Kept = len(sessions)
	return sessions, report, nil
}

// WriteSessions écrit les sessions propres dans un fichier CSV
func WriteSessions(path string, sessions []Session) error {
	text := sessionsComment + sessionsHeader + "\n"
	for _, s := range sessions {
		text += fmt.Sprintf("%.3f,%.3f,%.3f,%.3f,%s\n", s.ArrivalH, s.StayH, s.EnergyKWh, s.DeclaredStayH, s.User)
	}
	return writeFile(path, text)
}

// ReadSessions relit un fichier écrit par WriteSessions (lignes vides et les lignes qui
// commencent par # ignorées).
func ReadSessions(path string) ([]Session, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var sessions []Session
	headerSeen := false
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line) // enlève aussi le \r des fichiers enregistrés sous Windows
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !headerSeen { // la première vraie ligne est l'en-tête des colonnes
			if line != sessionsHeader {
				return nil, fmt.Errorf("%s, ligne %d : en-tête inattendu %q (attendu %q)", path, i+1, line, sessionsHeader)
			}
			headerSeen = true
			continue
		}

		columns := strings.Split(line, ",")
		if len(columns) != 5 {
			return nil, fmt.Errorf("%s, ligne %d : %d colonnes au lieu de 5", path, i+1, len(columns))
		}
		arrival, err1 := strconv.ParseFloat(columns[0], 64)
		stay, err2 := strconv.ParseFloat(columns[1], 64)
		energy, err3 := strconv.ParseFloat(columns[2], 64)
		planned, err4 := strconv.ParseFloat(columns[3], 64)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			return nil, fmt.Errorf("%s, ligne %d : nombre illisible dans %q", path, i+1, line)
		}
		sessions = append(sessions, Session{ArrivalH: arrival, StayH: stay, EnergyKWh: energy, DeclaredStayH: planned, User: columns[4]})
	}
	if len(sessions) == 0 {
		return nil, fmt.Errorf("aucune session dans %q", path)
	}
	return sessions, nil
}

// writeFile écrit un texte dans un fichier, en créant d'abord le dossier s'il n'existe pas.
// (0755 et 0644 sont les droits d'accès habituels d'un dossier et d'un fichier.)
func writeFile(path, text string) error {
	err := os.MkdirAll(filepath.Dir(path), 0755)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0644)
}
