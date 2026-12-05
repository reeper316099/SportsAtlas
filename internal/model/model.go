// Package model holds the plain data types of a season. docs/DATA_FORMAT.md explains each field.
//
// A pointer field (such as *int) can be nil, which means "not available". A plain 0 could not
// say that, and the app must never pretend a missing number is zero.
package model

// Status says whether a game has been played.
type Status string

// The four possible game states.
const (
	Final      Status = "final"
	Scheduled  Status = "scheduled"
	InProgress Status = "in_progress"
	Cancelled  Status = "cancelled"
)

// Play categories written by the pipeline.
const (
	Run     = "run"
	Pass    = "pass"
	Special = "special"
	Penalty = "penalty"
	Admin   = "admin"
	Other   = "other"
)

// Season is the whole dataset.
type Season struct {
	SchemaVersion int          `json:"schemaVersion"`
	Demo          bool         `json:"demo"`
	Team          string       `json:"team"`
	Year          int          `json:"season"`
	RefreshedAt   string       `json:"refreshedAt"`
	Games         []Game       `json:"games"`
	Roster        []Player     `json:"roster"`
	PlayerStats   []SeasonStat `json:"playerSeasonStats"`
	Rankings      []Ranking    `json:"rankings"`
}

// Side is one team's half of a game.
type Side struct {
	Team       string  `json:"team"`
	Conference *string `json:"conference"`
	Points     *int    `json:"points"`
	LineScores []int   `json:"lineScores"`
}

// Game is one entry on the schedule.
type Game struct {
	ID             int                          `json:"id"`
	Week           int                          `json:"week"`
	SeasonType     string                       `json:"seasonType"`
	Date           string                       `json:"date"`
	NeutralSite    bool                         `json:"neutralSite"`
	ConferenceGame bool                         `json:"conferenceGame"`
	Venue          *string                      `json:"venue"`
	Home           Side                         `json:"home"`
	Away           Side                         `json:"away"`
	Status         Status                       `json:"status"`
	Plays          []Play                       `json:"plays"`
	Drives         []Drive                      `json:"drives"`
	TeamStats      map[string]map[string]string `json:"teamStats"` // official box score
	PlayerStats    []GameStat                   `json:"playerStats"`
	WinProbability []WinPoint                   `json:"winProbability"`
}

// Play is one entry of the play-by-play.
type Play struct {
	ID           string   `json:"id"`
	DriveID      string   `json:"driveId"`
	DriveNumber  int      `json:"driveNumber"`
	PlayNumber   int      `json:"playNumber"`
	Period       int      `json:"period"`
	ClockSeconds *int     `json:"clockSeconds"`
	Offense      string   `json:"offense"`
	Defense      string   `json:"defense"`
	HomeScore    int      `json:"homeScore"`
	AwayScore    int      `json:"awayScore"`
	Down         *int     `json:"down"`
	Distance     *int     `json:"distance"`
	YardLine     *int     `json:"yardLine"`
	YardsToGoal  *int     `json:"yardsToGoal"`
	YardsGained  *int     `json:"yardsGained"`
	Scoring      bool     `json:"scoring"`
	Type         string   `json:"type"`
	Category     string   `json:"category"`
	Turnover     bool     `json:"turnover"`
	Touchdown    bool     `json:"touchdown"`
	Text         *string  `json:"text"`
	PPA          *float64 `json:"ppa"`
}

// Drive is one possession.
type Drive struct {
	ID                string `json:"id"`
	Number            int    `json:"number"`
	Offense           string `json:"offense"`
	Defense           string `json:"defense"`
	StartPeriod       int    `json:"startPeriod"`
	StartClockSeconds *int   `json:"startClockSeconds"`
	StartYardsToGoal  *int   `json:"startYardsToGoal"`
	EndPeriod         int    `json:"endPeriod"`
	EndClockSeconds   *int   `json:"endClockSeconds"`
	EndYardsToGoal    *int   `json:"endYardsToGoal"`
	Plays             *int   `json:"plays"`
	Yards             *int   `json:"yards"`
	ElapsedSeconds    *int   `json:"elapsedSeconds"`
	Result            string `json:"result"`
	Outcome           string `json:"outcome"`
	Points            int    `json:"points"`
	OpponentPoints    int    `json:"opponentPoints"`
}

// WinPoint is the data provider's model estimate of the home team's chance at one play.
type WinPoint struct {
	PlayID string   `json:"playId"`
	Home   *float64 `json:"home"`
}

// Player is a roster entry.
type Player struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Jersey   *int    `json:"jersey"`
	Position *string `json:"position"`
	Year     *int    `json:"year"`
}

// GameStat is one player number from one game.
type GameStat struct {
	Team     string `json:"team"`
	PlayerID string `json:"playerId"`
	Name     string `json:"name"`
	Category string `json:"category"`
	StatType string `json:"statType"`
	Value    string `json:"value"`
}

// SeasonStat is one player's season total.
type SeasonStat struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	StatType string `json:"statType"`
	Value    string `json:"value"`
}

// Ranking is one school's place in one weekly poll.
type Ranking struct {
	SeasonType string `json:"seasonType"`
	Week       int    `json:"week"`
	Poll       string `json:"poll"`
	School     string `json:"school"`
	Rank       *int   `json:"rank"`
}
