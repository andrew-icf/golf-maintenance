package models

// A person on a duty or a hole
type AssignedPerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// One day's answer for a duty or a hole. Changed is true when a one-day change decided it, and
// People is empty when the day was set to "Not assigned".
type AssignmentDay struct {
	Date    string           `json:"date"`
	Changed bool             `json:"changed"`
	People  []AssignedPerson `json:"people"`
}

// The people on a duty, held across the whole club. Standing is the usual list, and Days is each
// day asked for, with any one-day change already applied.
type DutyAssignments struct {
	DutyID   string           `json:"duty_id"`
	Code     string           `json:"code"`
	Name     string           `json:"name"`
	Standing []AssignedPerson `json:"standing"`
	Days     []AssignmentDay  `json:"days"`
}

// The greenskeepers on a hole, in the same shape
type HoleAssignments struct {
	HoleID   string           `json:"hole_id"`
	Standing []AssignedPerson `json:"standing"`
	Days     []AssignmentDay  `json:"days"`
}

// Date is the club's date, so the page knows which day "today" is
type Assignments struct {
	Date   string            `json:"date"`
	Duties []DutyAssignments `json:"duties"`
	Holes  []HoleAssignments `json:"holes"`
}
