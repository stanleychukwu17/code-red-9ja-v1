package simulation

import (
	"fmt"
	"math/rand"
	"strings"
)

const (
	WaveArrival         = "arrival"
	WaveSetup           = "setup"
	WaveActive          = "active"
	WaveIssuesSurge     = "issues_surge"
	WaveCounting        = "counting"
	WaveResultsDeclared = "results_declared"
	WaveCollation       = "collation"
	WaveMixed           = "mixed"
)

type GeneratedUpdateScript struct {
	StatusCategoryID int16
	StatusSlug       string
	StatusOptionID   *int16
	IssueOptionID    *int16
	IssueCategoryID  *int16
	IsEmergency      bool
	Title            string
	Message          string
}

func int16Ptr(v int16) *int16 {
	return &v
}

// IssueOptionCategoryID maps deterministic polling_unit_issue_options.id values
// (from 20260702115000_polling_unit_updates.sql) to their issue_category_id.
func IssueOptionCategoryID(optionID int16) int16 {
	switch {
	case (optionID >= 1 && optionID <= 7) || (optionID >= 25 && optionID <= 28):
		return 1 // Security & Violence
	case (optionID >= 8 && optionID <= 11) || (optionID >= 29 && optionID <= 31):
		return 2 // Technical & BVAS
	case (optionID >= 12 && optionID <= 16) || (optionID >= 32 && optionID <= 35):
		return 3 // Logistics & Materials
	case (optionID >= 17 && optionID <= 24) || (optionID >= 36 && optionID <= 40):
		return 4 // Electoral Malpractice
	default:
		return 3
	}
}

func formatPULabel(puName, puCode, wardName string) string {
	code := strings.TrimSpace(puCode)
	name := strings.TrimSpace(puName)
	ward := strings.TrimSpace(wardName)

	switch {
	case code != "" && name != "":
		return fmt.Sprintf("PU %s (%s)", code, name)
	case name != "":
		return name
	case code != "":
		return "PU " + code
	case ward != "":
		return ward + " Ward"
	default:
		return "Polling Unit"
	}
}

func shortPURef(puCode, wardName string) string {
	code := strings.TrimSpace(puCode)
	if code != "" {
		return "PU " + code
	}
	ward := strings.TrimSpace(wardName)
	if ward != "" {
		return ward
	}
	return "Polling Unit"
}

type scriptTemplate struct {
	statusCatID int16
	statusSlug  string
	statusOptID *int16
	title       func(ref, full, ward, lga string) string
	message     func(ref, full, ward, lga string) string
}

type issueTemplate struct {
	optionID    int16
	isEmergency bool
	title       func(ref, full, ward, lga string) string
	message     func(ref, full, ward, lga string) string
}

var agentCalmTemplates = map[string][]scriptTemplate{
	WaveArrival: {
		{
			statusCatID: 1, statusSlug: "just_arrived", statusOptID: nil,
			title:   func(ref, _, ward, _ string) string { return fmt.Sprintf("Agent arrived at %s (%s)", ref, ward) },
			message: func(_, full, ward, lga string) string { return fmt.Sprintf("Polling agent physically checked in at %s in %s Ward, %s LGA. Early voters are gathering ahead of setup.", full, ward, lga) },
		},
		{
			statusCatID: 1, statusSlug: "just_arrived", statusOptID: nil,
			title:   func(ref, _, _, lga string) string { return fmt.Sprintf("Checked in early at %s, %s", ref, lga) },
			message: func(_, full, ward, lga string) string { return fmt.Sprintf("On ground at %s (%s Ward, %s LGA). Premises are calm and ready for INEC material delivery.", full, ward, lga) },
		},
	},
	WaveSetup: {
		{
			statusCatID: 2, statusSlug: "not_started", statusOptID: int16Ptr(1),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("INEC setting up cubicles at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("INEC presiding officer and NYSC ad-hoc staff have arrived at %s (%s Ward) and are mounting the voting cubicle and ballot boxes.", full, ward) },
		},
		{
			statusCatID: 2, statusSlug: "not_started", statusOptID: int16Ptr(2),
			title:   func(ref, _, ward, _ string) string { return fmt.Sprintf("Awaiting INEC officials at %s (%s)", ref, ward) },
			message: func(_, full, ward, lga string) string { return fmt.Sprintf("Voters have formed an orderly line at %s in %s Ward, %s LGA while awaiting the INEC team from the RAC center.", full, ward, lga) },
		},
		{
			statusCatID: 2, statusSlug: "not_started", statusOptID: int16Ptr(4),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Morning voter queue forming at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("Security personnel are present at %s (%s Ward) and voter queue formation is underway smoothly ahead of accreditation.", full, ward) },
		},
	},
	WaveActive: {
		{
			statusCatID: 3, statusSlug: "active", statusOptID: int16Ptr(7),
			title:   func(ref, _, ward, _ string) string { return fmt.Sprintf("Smooth peaceful voting at %s (%s)", ref, ward) },
			message: func(_, full, ward, lga string) string { return fmt.Sprintf("Accreditation and voting are proceeding smoothly at %s in %s Ward, %s LGA. BVAS capture is fast and voters are orderly.", full, ward, lga) },
		},
		{
			statusCatID: 3, statusSlug: "active", statusOptID: int16Ptr(8),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("High voter turnout observed at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("Long, peaceful voter queue at %s (%s Ward). Two BVAS lines are active and polling officials are processing voters steadily.", full, ward) },
		},
		{
			statusCatID: 3, statusSlug: "active", statusOptID: int16Ptr(10),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Slow BVAS accreditation at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("Voting continues at %s (%s Ward), though BVAS fingerprint recognition is moving slowly for older voters.", full, ward) },
		},
		{
			statusCatID: 3, statusSlug: "active", statusOptID: int16Ptr(11),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Priority voting active at %s", ref) },
			message: func(_, full, _, lga string) string { return fmt.Sprintf("Elderly, pregnant, and PWD voters are being given priority access at %s in %s LGA under peaceful supervision.", full, lga) },
		},
	},
	WaveCounting: {
		{
			statusCatID: 6, statusSlug: "concluded", statusOptID: int16Ptr(23),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Voting queue closed peacefully at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("Queue officially closed at cutoff time at %s (%s Ward). Remaining voters in line cast their ballots and unused ballots were cancelled.", full, ward) },
		},
		{
			statusCatID: 7, statusSlug: "counting_sorting", statusOptID: int16Ptr(27),
			title:   func(ref, _, ward, _ string) string { return fmt.Sprintf("Public ballot sorting underway at %s (%s)", ref, ward) },
			message: func(_, full, ward, lga string) string { return fmt.Sprintf("Ballot boxes have been opened in public view at %s (%s Ward, %s LGA). Sorting by party is actively underway with all agents watching.", full, ward, lga) },
		},
		{
			statusCatID: 7, statusSlug: "counting_sorting", statusOptID: int16Ptr(28),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Public ballot counting live at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("Presiding officer is calling out and displaying each ballot aloud at %s (%s Ward). Party agents are recording the tally.", full, ward) },
		},
		{
			statusCatID: 7, statusSlug: "counting_sorting", statusOptID: int16Ptr(30),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Torchlight ballot counting at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("Dusk has fallen at %s (%s Ward). Agents and citizens are using phone flashlights to keep public ballot tallying transparent.", full, ward) },
		},
	},
	WaveResultsDeclared: {
		{
			statusCatID: 8, statusSlug: "results_declared", statusOptID: int16Ptr(32),
			title:   func(ref, _, ward, _ string) string { return fmt.Sprintf("EC8A signed and declared at %s (%s)", ref, ward) },
			message: func(_, full, ward, lga string) string { return fmt.Sprintf("Official Form EC8A results have been announced aloud and countersigned by party agents at %s (%s Ward, %s LGA).", full, ward, lga) },
		},
		{
			statusCatID: 8, statusSlug: "results_declared", statusOptID: int16Ptr(33),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("EC8A pasted on wall at %s", ref) },
			message: func(_, full, ward, _ string) string { return fmt.Sprintf("Presiding officer pasted the stamped Form EC8A at %s (%s Ward) for public view and issued duplicate copies to all party agents.", full, ward) },
		},
		{
			statusCatID: 8, statusSlug: "results_declared", statusOptID: int16Ptr(34),
			title:   func(ref, _, _, _ string) string { return fmt.Sprintf("BVAS result transmitted at %s", ref) },
			message: func(_, full, _, lga string) string { return fmt.Sprintf("Result snapshotted and transmitted via BVAS at %s (%s LGA). Duplicate EC8A copy is secured for upload.", full, lga) },
		},
	},
}

var agentNonEmergencyIssues = []issueTemplate{
	{
		optionID: 8, isEmergency: false,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("BVAS battery drain at %s", ref) },
		message: func(_, full, ward, _ string) string { return fmt.Sprintf("Accreditation paused temporarily at %s (%s Ward) due to BVAS battery depletion. Presiding officer has requested a backup power bank.", full, ward) },
	},
	{
		optionID: 10, isEmergency: false,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("BVAS biometric failure at %s", ref) },
		message: func(_, full, ward, _ string) string { return fmt.Sprintf("BVAS unit failing fingerprint and facial capture for several voters at %s (%s Ward). Technical support contacted.", full, ward) },
	},
	{
		optionID: 12, isEmergency: false,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Delayed electoral materials at %s", ref) },
		message: func(_, full, ward, lga string) string { return fmt.Sprintf("Sensitive election materials arrived behind schedule at %s (%s Ward, %s LGA), delaying queue processing.", full, ward, lga) },
	},
	{
		optionID: 13, isEmergency: false,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Ballot paper shortage at %s", ref) },
		message: func(_, full, ward, _ string) string { return fmt.Sprintf("Polling unit %s (%s Ward) is running short on ballot papers relative to the accredited queue. Resupply requested from RAC.", full, ward) },
	},
	{
		optionID: 17, isEmergency: false,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("Suspected vote buying near %s", ref) },
		message: func(_, full, ward, _ string) string { return fmt.Sprintf("Suspicious inducements and vote solicitation observed just outside the perimeter of %s (%s Ward). Security alerted.", full, ward) },
	},
}

var agentEmergencyIssues = []issueTemplate{
	{
		optionID: 1, isEmergency: true,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("URGENT: Violence reported at %s", ref) },
		message: func(_, full, ward, lga string) string { return fmt.Sprintf("Emergency disruption at %s (%s Ward, %s LGA): altercation and fighting broke out near the queue. Immediate police reinforcement needed.", full, ward, lga) },
	},
	{
		optionID: 2, isEmergency: true,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("EMERGENCY: Ballot box snatching at %s", ref) },
		message: func(_, full, ward, lga string) string { return fmt.Sprintf("Armed hoodlums attempted to snatch the ballot box at %s (%s Ward, %s LGA). Voting halted immediately for agent and voter safety.", full, ward, lga) },
	},
	{
		optionID: 3, isEmergency: true,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("URGENT: Thugs disrupting voting at %s", ref) },
		message: func(_, full, ward, _ string) string { return fmt.Sprintf("Group of thugs stormed %s (%s Ward) and dispersed voters. INEC staff have secured the BVAS device pending security clearance.", full, ward) },
	},
	{
		optionID: 21, isEmergency: true,
		title:   func(ref, _, _, _ string) string { return fmt.Sprintf("ALERT: Result falsification attempt at %s", ref) },
		message: func(_, full, ward, _ string) string { return fmt.Sprintf("Critical malpractice alert at %s (%s Ward): unauthorized alteration of EC8A tally attempted during counting. Agents are objecting.", full, ward) },
	},
}

// BuildAgentUpdateScript generates a realistic, context-specific polling agent update.
func BuildAgentUpdateScript(rng *rand.Rand, wave string, issueRate, emergencyRate int, puName, puCode, wardName, lgaName string) GeneratedUpdateScript {
	effectiveWave := wave
	if effectiveWave == WaveMixed || effectiveWave == WaveCollation {
		// In mixed mode pick across active lifecycle; in collation mode agents declare results
		if effectiveWave == WaveCollation {
			effectiveWave = WaveResultsDeclared
		} else {
			choices := []string{WaveArrival, WaveSetup, WaveActive, WaveActive, WaveCounting, WaveResultsDeclared}
			effectiveWave = choices[rng.Intn(len(choices))]
		}
	}

	effIssueRate := issueRate
	effEmergencyRate := emergencyRate
	if effectiveWave == WaveIssuesSurge {
		if effIssueRate < 50 {
			effIssueRate = 50
		}
		if effEmergencyRate < 20 {
			effEmergencyRate = 20
		}
	}

	ref := shortPURef(puCode, wardName)
	full := formatPULabel(puName, puCode, wardName)
	ward := strings.TrimSpace(wardName)
	if ward == "" {
		ward = "Assigned"
	}
	lga := strings.TrimSpace(lgaName)
	if lga == "" {
		lga = "Local"
	}

	// Check emergency first (emergencies always attach a critical issue)
	if effEmergencyRate > 0 && rng.Intn(100) < effEmergencyRate {
		iss := agentEmergencyIssues[rng.Intn(len(agentEmergencyIssues))]
		catID := IssueOptionCategoryID(iss.optionID)
		return GeneratedUpdateScript{
			StatusCategoryID: 5, // disrupted
			StatusSlug:       "disrupted",
			StatusOptionID:   int16Ptr(18 + int16(rng.Intn(2))),
			IssueOptionID:    int16Ptr(iss.optionID),
			IssueCategoryID:  int16Ptr(catID),
			IsEmergency:      true,
			Title:            iss.title(ref, full, ward, lga),
			Message:          iss.message(ref, full, ward, lga),
		}
	}

	// Non-emergency issue (active or suspended depending on option)
	if effectiveWave != WaveArrival && effIssueRate > 0 && rng.Intn(100) < effIssueRate {
		iss := agentNonEmergencyIssues[rng.Intn(len(agentNonEmergencyIssues))]
		catID := IssueOptionCategoryID(iss.optionID)
		statusCat := int16(4) // suspended
		statusSlug := "suspended"
		statusOpt := int16(13)
		if iss.optionID == 13 || iss.optionID == 12 {
			statusOpt = 14
		} else if iss.optionID == 17 {
			statusCat = 3
			statusSlug = "active"
			statusOpt = 12
		}

		return GeneratedUpdateScript{
			StatusCategoryID: statusCat,
			StatusSlug:       statusSlug,
			StatusOptionID:   int16Ptr(statusOpt),
			IssueOptionID:    int16Ptr(iss.optionID),
			IssueCategoryID:  int16Ptr(catID),
			IsEmergency:      false,
			Title:            iss.title(ref, full, ward, lga),
			Message:          iss.message(ref, full, ward, lga),
		}
	}

	// Calm lifecycle update
	templates, ok := agentCalmTemplates[effectiveWave]
	if !ok || len(templates) == 0 {
		templates = agentCalmTemplates[WaveActive]
	}
	tpl := templates[rng.Intn(len(templates))]
	return GeneratedUpdateScript{
		StatusCategoryID: tpl.statusCatID,
		StatusSlug:       tpl.statusSlug,
		StatusOptionID:   tpl.statusOptID,
		IsEmergency:      false,
		Title:            tpl.title(ref, full, ward, lga),
		Message:          tpl.message(ref, full, ward, lga),
	}
}

// BuildSupervisorUpdateScript generates a realistic ward/LGA/state supervisor update.
func BuildSupervisorUpdateScript(rng *rand.Rand, wave string, roleType string, issueRate, emergencyRate int, areaName, stateName string) GeneratedUpdateScript {
	area := strings.TrimSpace(areaName)
	if area == "" {
		area = strings.TrimSpace(stateName)
	}
	if area == "" {
		area = "Assigned Jurisdiction"
	}

	tier := "Ward"
	form := "EC8B"
	switch roleType {
	case "lga_election_supervisor":
		tier = "LGA"
		form = "EC8C"
	case "state_election_supervisor":
		tier = "State"
		form = "EC8D"
	}

	effIssueRate := issueRate
	effEmergencyRate := emergencyRate
	if wave == WaveIssuesSurge {
		if effIssueRate < 45 {
			effIssueRate = 45
		}
		if effEmergencyRate < 15 {
			effEmergencyRate = 15
		}
	}

	// Emergency security / collation issue
	if effEmergencyRate > 0 && rng.Intn(100) < effEmergencyRate {
		opt := int16(25) // Violence or thuggery at collation centre
		if rng.Intn(2) == 1 {
			opt = 37 // Result falsification or figure alteration at collation
		}
		cat := IssueOptionCategoryID(opt)
		if opt == 25 {
			return GeneratedUpdateScript{
				StatusCategoryID: 12,
				StatusSlug:       "security",
				StatusOptionID:   int16Ptr(52),
				IssueOptionID:    int16Ptr(opt),
				IssueCategoryID:  int16Ptr(cat),
				IsEmergency:      true,
				Title:            fmt.Sprintf("URGENT: Security incident in %s (%s)", area, tier),
				Message:          fmt.Sprintf("%s supervisor reports severe disruption and thuggery near collation/field points in %s (%s State). Immediate tactical response requested.", tier, area, stateName),
			}
		}
		return GeneratedUpdateScript{
			StatusCategoryID: 9,
			StatusSlug:       "collation_centre",
			StatusOptionID:   int16Ptr(40),
			IssueOptionID:    int16Ptr(opt),
			IssueCategoryID:  int16Ptr(cat),
			IsEmergency:      true,
			Title:            fmt.Sprintf("ALERT: %s figure alteration in %s", form, area),
			Message:          fmt.Sprintf("%s supervisor flagged discrepancies between field EC8A tallies and figures entered onto %s at %s Collation Centre.", tier, form, area),
		}
	}

	// Non-emergency supervisor issue
	if effIssueRate > 0 && rng.Intn(100) < effIssueRate {
		supIssues := []struct {
			opt   int16
			cat   int16
			stCat int16
			slug  string
			stOpt int16
			title string
			msg   string
		}{
			{
				opt: 29, cat: 2, stCat: 11, slug: "logistics", stOpt: 49,
				title: fmt.Sprintf("Multiple BVAS failures across %s", area),
				msg:   fmt.Sprintf("%s supervisor reports BVAS slowdowns across multiple polling units in %s. RAC technicians have been dispatched.", tier, area),
			},
			{
				opt: 32, cat: 3, stCat: 11, slug: "logistics", stOpt: 48,
				title: fmt.Sprintf("RAC material dispatch delay in %s", area),
				msg:   fmt.Sprintf("%s supervisor monitoring sensitive material dispatch at %s RAC. Some units experienced delayed departure.", tier, area),
			},
			{
				opt: 34, cat: 3, stCat: 10, slug: "field_monitoring", stOpt: 46,
				title: fmt.Sprintf("Agent support deployed in %s", area),
				msg:   fmt.Sprintf("%s supervisor coordinated backup coverage for an unreachable polling unit agent in %s.", tier, area),
			},
		}
		picked := supIssues[rng.Intn(len(supIssues))]
		return GeneratedUpdateScript{
			StatusCategoryID: picked.stCat,
			StatusSlug:       picked.slug,
			StatusOptionID:   int16Ptr(picked.stOpt),
			IssueOptionID:    int16Ptr(picked.opt),
			IssueCategoryID:  int16Ptr(picked.cat),
			IsEmergency:      false,
			Title:            picked.title,
			Message:          picked.msg,
		}
	}

	// Calm supervisor waves
	switch wave {
	case WaveArrival, WaveSetup:
		return GeneratedUpdateScript{
			StatusCategoryID: 11,
			StatusSlug:       "logistics",
			StatusOptionID:   int16Ptr(50),
			IsEmergency:      false,
			Title:            fmt.Sprintf("RAC dispatch monitoring in %s (%s)", area, tier),
			Message:          fmt.Sprintf("%s supervisor overseeing INEC material distribution and agent check-ins across %s, %s State.", tier, area, stateName),
		}
	case WaveCounting, WaveResultsDeclared, WaveCollation:
		stOpt := int16(37 + rng.Intn(3)) // 37 Arrived, 38 Receiving, 39 In Progress
		if wave == WaveCollation && rng.Intn(10) < 3 {
			stOpt = 41 // Collation Concluded
		}
		return GeneratedUpdateScript{
			StatusCategoryID: 9,
			StatusSlug:       "collation_centre",
			StatusOptionID:   int16Ptr(stOpt),
			IsEmergency:      false,
			Title:            fmt.Sprintf("%s collation active at %s (%s)", form, area, tier),
			Message:          fmt.Sprintf("%s supervisor stationed at %s Collation Centre verifying incoming EC8A copies against official %s collation sheets.", tier, area, form),
		}
	default:
		stOpt := int16(43 + rng.Intn(3)) // 43 Routine Inspection, 44 Low Turnout, 45 Smooth Process
		return GeneratedUpdateScript{
			StatusCategoryID: 10,
			StatusSlug:       "field_monitoring",
			StatusOptionID:   int16Ptr(stOpt),
			IsEmergency:      false,
			Title:            fmt.Sprintf("Field inspection smooth in %s (%s)", area, tier),
			Message:          fmt.Sprintf("%s supervisor completed routine inspection across polling units in %s, %s State. Accreditation and voting are peaceful.", tier, area, stateName),
		}
	}
}
