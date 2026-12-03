package main

import (
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	sim "free9ja/api/internal/service/simulation"
)

// i16 returns a pointer to the given int16 value.
func i16(v int16) *int16 {
	return &v
}

// issueOptionCategoryID maps deterministic polling_unit_issue_options.id values
// (from packages/ui/src/lib/update-options.ts) to their issue_category_id.
func issueOptionCategoryID(optionID int16) int16 {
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

// pick returns a uniformly random element from items using rng.
func pick[T any](rng *rand.Rand, items []T) T {
	return items[rng.Intn(len(items))]
}

// --- Combinatorial Phrase Pools ---
var arrivalTitles = []string{
	"Agent checked in at {pu_code} ({ward})",
	"Early arrival confirmed at {pu_code}",
	"On ground at {pu_name}, {ward} Ward",
	"Agent arrived at {pu_code} in {lga}",
	"Polling agent present at {pu_code}",
	"Morning check-in completed at {pu_code}",
}

var arrivalOpenings = []string{
	"Physically arrived and checked in at {pu_name} ({pu_code}) in {ward} Ward, {lga} LGA.",
	"Agent is on site at {pu_code} ({pu_name}) within {ward} Ward, {lga}.",
	"Checked in at {pu_name} ({pu_code}), {ward} Ward ahead of scheduled poll opening.",
	"Arrived at {pu_code} polling premises in {ward} Ward, {lga} LGA.",
}

var arrivalDetails = []string{
	"Early voters are already gathering outside the gate while premises remain calm.",
	"The environment is peaceful and party accreditation tags are clearly displayed.",
	"Voters are beginning to trickle in; awaiting arrival of INEC ad-hoc staff from the RAC.",
	"Premises are accessible, dry, and clear for polling cubicle setup.",
	"Local community observers and early voters are waiting orderly.",
	"Security presence is visible nearby and morning mood is calm.",
}

type tplEntry struct {
	optID  int16
	titles []string
	bodies []string
}

var setupTemplates = []tplEntry{
	{
		optID: 1,
		titles: []string{
			"INEC setting up cubicles at {pu_code}",
			"Presiding officer preparing {pu_code} ({ward})",
			"Polling booths mounted at {pu_code}",
			"INEC officials arranging materials at {pu_code}",
		},
		bodies: []string{
			"INEC presiding officer and NYSC corps members arrived at {pu_name} ({pu_code}) and are mounting voting cubicles and ballot boxes.",
			"Ad-hoc staff are unpacking sensitive materials, ink pads, and BVAS devices at {pu_code} in {ward} Ward.",
			"Booth layout and queue demarcation are underway at {pu_name}, {lga} LGA ahead of voter accreditation.",
		},
	},
	{
		optID: 2,
		titles: []string{
			"Awaiting INEC officials at {pu_code}",
			"Voters queued awaiting INEC at {pu_code}",
			"INEC team yet to arrive at {pu_code} ({ward})",
			"Morning wait ongoing at {pu_code}",
		},
		bodies: []string{
			"Registered voters have started queuing at {pu_name} ({pu_code}) in {ward} Ward while awaiting the INEC team from the RAC.",
			"Premises at {pu_code} ({lga} LGA) are calm and orderly, though INEC officials are still in transit.",
			"Early morning turnout is building at {pu_name}; party agents are coordinating with voters as we wait for officials.",
		},
	},
	{
		optID: 3,
		titles: []string{
			"Awaiting RAC material distribution at {pu_code}",
			"Materials expected shortly at {pu_code}",
			"RAC dispatch pending for {pu_code} ({ward})",
		},
		bodies: []string{
			"Officials at {pu_code} ({ward} Ward) confirmed ballot papers and BVAS units are being dispatched from the RAC.",
			"Voters at {pu_name} are patient while waiting for sensitive election materials to reach the unit.",
			"Setup cannot begin yet at {pu_code} in {lga} LGA pending arrival of ballot boxes and EC8A sheets.",
		},
	},
	{
		optID: 4,
		titles: []string{
			"Voter queue forming at {pu_code}",
			"Orderly morning queue at {pu_code} ({ward})",
			"Accreditation queue building at {pu_code}",
		},
		bodies: []string{
			"An orderly voter queue is forming at {pu_name} ({pu_code}) in {ward} Ward ahead of accreditation.",
			"Over 80 voters have already lined up peacefully at {pu_code}, {lga} LGA awaiting opening.",
			"Queue marshals and early arrivals are organizing separate lines for elderly and regular voters at {pu_code}.",
		},
	},
	{
		optID: 5,
		titles: []string{
			"Security officials stationed at {pu_code}",
			"Police & NSCDC present at {pu_code}",
			"Security deployed at {pu_code} ({ward})",
		},
		bodies: []string{
			"Unarmed police and NSCDC officers have taken post at {pu_name} ({pu_code}) in {ward} Ward; atmosphere is peaceful.",
			"Security personnel arrived early at {pu_code} ({lga} LGA) and are keeping the perimeter orderly.",
			"Law enforcement presence is visible at {pu_name}, reassuring voters ahead of accreditation.",
		},
	},
}

var activeTemplates = []tplEntry{
	{
		optID: 7,
		titles: []string{
			"Smooth peaceful voting at {pu_code}",
			"Steady accreditation & voting at {pu_code}",
			"Calm voter flow at {pu_code} ({ward})",
			"BVAS verification running smoothly at {pu_code}",
			"Orderly voting ongoing at {pu_code}",
		},
		bodies: []string{
			"Accreditation and voting are proceeding smoothly at {pu_name} ({pu_code}) in {ward} Ward, {lga} LGA.",
			"BVAS facial and fingerprint checks are fast at {pu_code}; voters are casting ballots without delay.",
			"Turnout is steady and peaceful at {pu_name}. Party agents and observers are monitoring calmly.",
			"Voters at {pu_code} ({ward} Ward) are moving through accreditation, ballot issuance, and dropping boxes smoothly.",
		},
	},
	{
		optID: 8,
		titles: []string{
			"High voter turnout at {pu_code} ({ward})",
			"Long peaceful queues at {pu_code}",
			"Heavy midday turnout at {pu_code}",
			"Crowded but orderly queue at {pu_code}",
		},
		bodies: []string{
			"Very high turnout at {pu_name} ({pu_code}) in {ward} Ward; queues extend along the perimeter but remain disciplined.",
			"Large crowd of voters waiting patiently at {pu_code}, {lga} LGA. Officials are using two BVAS units to speed up flow.",
			"Midday surge recorded at {pu_name}; voters are staying calm as accreditation continues steadily.",
		},
	},
	{
		optID: 9,
		titles: []string{
			"Moderate / low turnout at {pu_code}",
			"Quiet voting session at {pu_code} ({ward})",
			"Light voter traffic at {pu_code}",
		},
		bodies: []string{
			"Voter traffic is relatively light at {pu_name} ({pu_code}), {ward} Ward; walk-in voters are accredited immediately.",
			"Calm and quiet afternoon at {pu_code} ({lga} LGA) with small batches of voters arriving steadily.",
			"No queues at {pu_name}; officials are seated and attending promptly to incoming voters.",
		},
	},
	{
		optID: 10,
		titles: []string{
			"Slow BVAS accreditation at {pu_code}",
			"BVAS fingerprint delay at {pu_code} ({ward})",
			"Queue moving slowly at {pu_code}",
		},
		bodies: []string{
			"Voting is active at {pu_name} ({pu_code}) in {ward} Ward, though BVAS fingerprint scanning is taking multiple tries for elderly voters.",
			"Accreditation pace slowed slightly at {pu_code} ({lga} LGA) as officials switch between fingerprint and facial capture.",
			"Queue at {pu_name} is moving slowly due to sluggish BVAS response, but voters remain patient.",
		},
	},
	{
		optID: 11,
		titles: []string{
			"Priority voting active at {pu_code}",
			"Elderly & PWD priority lane at {pu_code}",
			"Inclusive voting observed at {pu_code} ({ward})",
		},
		bodies: []string{
			"Elderly, pregnant, and PWD voters are being fast-tracked into the voting cubicle at {pu_name} ({pu_code}), {ward} Ward.",
			"Presiding officer at {pu_code} ({lga} LGA) set up a dedicated priority queue for senior citizens and nursing mothers.",
			"Priority access is running smoothly at {pu_name} with full cooperation from voters in the main queue.",
		},
	},
	{
		optID: 12,
		titles: []string{
			"Afternoon voting update from {pu_code}",
			"Polling unit check-in at {pu_code} ({ward})",
			"Voting on schedule at {pu_code}",
			"Mid-afternoon status at {pu_code}",
		},
		bodies: []string{
			"Voting continues peacefully at {pu_name} ({pu_code}) in {ward} Ward, {lga} LGA with transparent ballot box placement.",
			"Polling officials at {pu_code} confirmed sufficient ballot papers for remaining accredited voters in the queue.",
			"All party agents remain seated and observant at {pu_name}; no security breaches reported.",
		},
	},
}

var activeFollowups = []string{
	"Accredited voter count continues climbing steadily.",
	"INEC staff are maintaining strict ballot secrecy inside the cubicle.",
	"Observers noted zero interference from security or outsiders.",
	"Water and shade are helping keep the queue calm.",
	"BVAS battery level is healthy and connected.",
	"Agents are cross-checking voter register ticks orderly.",
}

type nonEmergIssueTpl struct {
	issueOptID  int16
	statusCatID int16
	statusSlug  string
	statusOptID int16
	titles      []string
	bodies      []string
}

var nonEmergIssues = []nonEmergIssueTpl{
	{
		issueOptID: 8, statusCatID: 4, statusSlug: "suspended", statusOptID: 13,
		titles: []string{
			"BVAS battery drain paused voting at {pu_code}",
			"Temporary BVAS power pause at {pu_code}",
		},
		bodies: []string{
			"Accreditation paused briefly at {pu_name} ({pu_code}), {ward} Ward due to BVAS battery depletion. Presiding officer requested a backup power bank.",
			"Voting suspended temporarily at {pu_code} ({lga} LGA) while INEC technician swaps the drained BVAS unit.",
		},
	},
	{
		issueOptID: 10, statusCatID: 4, statusSlug: "suspended", statusOptID: 13,
		titles: []string{
			"BVAS biometric capture issue at {pu_code}",
			"BVAS calibration pause at {pu_code} ({ward})",
		},
		bodies: []string{
			"BVAS device at {pu_name} ({pu_code}) failed consecutive fingerprint reads; officials paused briefly to recalibrate with RAC support.",
			"Technical hiccup on BVAS facial recognition caused a short hold at {pu_code} in {ward} Ward.",
		},
	},
	{
		issueOptID: 12, statusCatID: 4, statusSlug: "suspended", statusOptID: 14,
		titles: []string{
			"Delayed material resupply at {pu_code}",
			"Awaiting extra ink & stamps at {pu_code}",
		},
		bodies: []string{
			"Voting paused temporarily at {pu_name} ({pu_code}) in {ward} Ward while waiting for additional indelible ink and stamps from the RAC.",
			"Material delay reported at {pu_code} ({lga} LGA); presiding officer contacted the supervisory presiding officer for resupply.",
		},
	},
	{
		issueOptID: 13, statusCatID: 4, statusSlug: "suspended", statusOptID: 14,
		titles: []string{
			"Ballot paper shortage at {pu_code}",
			"Awaiting extra ballot booklets at {pu_code} ({ward})",
		},
		bodies: []string{
			"Polling unit {pu_name} ({pu_code}) paused briefly after running low on ballot papers relative to the accredited queue. Resupply en route from RAC.",
			"Shortage of ballot booklets at {pu_code} ({ward} Ward, {lga} LGA); voters waiting calmly for replenishment.",
		},
	},
	{
		issueOptID: 15, statusCatID: 4, statusSlug: "suspended", statusOptID: 16,
		titles: []string{
			"Rain / weather pause at {pu_code}",
			"Brief pause to restore queue order at {pu_code}",
		},
		bodies: []string{
			"Heavy afternoon rain forced a brief suspension at {pu_name} ({pu_code}) in {ward} Ward while ballot boxes were moved under cover.",
			"Officials called a 15-minute pause at {pu_code} ({lga} LGA) to reorganize the crowded queue and protect sensitive materials.",
		},
	},
	{
		issueOptID: 17, statusCatID: 3, statusSlug: "active", statusOptID: 12,
		titles: []string{
			"Suspected vote buying near {pu_code}",
			"Inducements reported outside {pu_code} ({ward})",
		},
		bodies: []string{
			"Voting continues inside {pu_name} ({pu_code}), but suspicious cash/gift inducements were spotted outside the {ward} Ward perimeter. Security alerted.",
			"Agent flagged suspected vote solicitation 50 meters from {pu_code} ({lga} LGA) while accreditation proceeds inside.",
		},
	},
}

var concludedTemplates = []tplEntry{
	{
		optID: 23,
		titles: []string{
			"Voting queue closed peacefully at {pu_code}",
			"Polls officially closed at {pu_code} ({ward})",
		},
		bodies: []string{
			"Voting queue officially closed at cutoff time at {pu_name} ({pu_code}) in {ward} Ward, {lga} LGA. Security sealed the back of the queue.",
			"Polls closed peacefully at {pu_code}; all remaining voters already inside the line are finishing up.",
		},
	},
	{
		optID: 24,
		titles: []string{
			"Last voter cast ballot at {pu_code}",
			"Final ballot dropped at {pu_code} ({ward})",
		},
		bodies: []string{
			"The last accredited voter in the queue has cast their ballot at {pu_name} ({pu_code}), {ward} Ward. Preparing for public sorting.",
			"Final voter processed at {pu_code} ({lga} LGA); presiding officer is preparing to close the BVAS accreditation register.",
		},
	},
	{
		optID: 25,
		titles: []string{
			"Unused ballots cancelled at {pu_code}",
			"Unused booklets stamped at {pu_code} ({ward})",
		},
		bodies: []string{
			"Unused ballot papers have been counted, cancelled, and sealed in view of party agents at {pu_name} ({pu_code}), {ward} Ward.",
			"Presiding officer reconciled accredited total against issued ballots and cancelled unused sheets at {pu_code} ({lga} LGA).",
		},
	},
}

var countingTemplates = []tplEntry{
	{
		optID: 27,
		titles: []string{
			"Public ballot sorting underway at {pu_code}",
			"Ballot boxes opened for sorting at {pu_code} ({ward})",
		},
		bodies: []string{
			"Ballot boxes have been emptied onto the table in public view at {pu_name} ({pu_code}), {ward} Ward. Party-by-party sorting is underway.",
			"Public sorting of cast ballots is actively progressing at {pu_code} ({lga} LGA) with citizens and party agents observing closely.",
		},
	},
	{
		optID: 28,
		titles: []string{
			"Public ballot counting live at {pu_code}",
			"Loud ballot tallying in progress at {pu_code} ({ward})",
		},
		bodies: []string{
			"Presiding officer is holding up each ballot and calling out votes aloud at {pu_name} ({pu_code}), {ward} Ward. Agents are recording tallies.",
			"Open ballot counting is ongoing at {pu_code} ({lga} LGA); rejected ballots are being shown clearly to all party agents.",
		},
	},
	{
		optID: 30,
		titles: []string{
			"Torchlight ballot counting at {pu_code}",
			"Dusk counting with flashlights at {pu_code} ({ward})",
		},
		bodies: []string{
			"Dusk has fallen at {pu_name} ({pu_code}) in {ward} Ward; agents and voters are holding up phone flashlights to keep counting transparent.",
			"Tallying continues into early evening under rechargeable lamps at {pu_code} ({lga} LGA) with full crowd visibility.",
		},
	},
}

var declaredTemplates = []tplEntry{
	{
		optID: 32,
		titles: []string{
			"EC8A signed and declared at {pu_code} ({ward})",
			"Official result declared at {pu_code}",
		},
		bodies: []string{
			"Official Form EC8A figures have been announced aloud and countersigned by party agents at {pu_name} ({pu_code}), {ward} Ward, {lga} LGA.",
			"Final polling unit results declared peacefully at {pu_code}; presiding officer and party agents signed the EC8A sheet.",
		},
	},
	{
		optID: 33,
		titles: []string{
			"EC8A pasted on wall at {pu_code}",
			"Stamped EC8A posted publicly at {pu_code} ({ward})",
		},
		bodies: []string{
			"Presiding officer pasted the stamped Form EC8A on the wall at {pu_name} ({pu_code}), {ward} Ward for public inspection and photo capture.",
			"Signed Form EC8A is pasted visibly at {pu_code} ({lga} LGA) with citizens taking photos of the official tally.",
		},
	},
	{
		optID: 34,
		titles: []string{
			"BVAS result transmitted at {pu_code}",
			"EC8A uploaded via BVAS at {pu_code} ({ward})",
		},
		bodies: []string{
			"Presiding officer captured the signed Form EC8A on BVAS and transmitted the polling unit result from {pu_name} ({pu_code}), {ward} Ward.",
			"Result snapshotted and transmitted from {pu_code} ({lga} LGA); duplicate EC8A copies issued to all party agents on ground.",
		},
	},
	{
		optID: 35,
		titles: []string{
			"Duplicate EC8A copies issued at {pu_code}",
			"Agent EC8A copies collected at {pu_code} ({ward})",
		},
		bodies: []string{
			"INEC officials issued duplicate stamped EC8A copies to all party agents at {pu_name} ({pu_code}), {ward} Ward before departing for ward collation.",
			"Verified EC8A duplicate copy secured by our agent at {pu_code} ({lga} LGA); escorting materials toward the ward collation centre.",
		},
	},
}

type emergencyTpl struct {
	issueOptID  int16
	statusOptID int16
	titles      []string
	bodies      []string
}

var emergencyDisruptions = []emergencyTpl{
	{
		issueOptID: 1, statusOptID: 18,
		titles: []string{
			"URGENT: Violence reported at {pu_code} ({ward})",
			"EMERGENCY: Fighting erupted at {pu_code}",
		},
		bodies: []string{
			"Critical incident at {pu_name} ({pu_code}) in {ward} Ward, {lga} LGA: violent altercation broke out near the ballot box. Voting halted immediately.",
			"Emergency disruption at {pu_code}: armed thugs clashed near the queue in {ward} Ward. Voters scattered for safety; police reinforcement needed.",
		},
	},
	{
		issueOptID: 2, statusOptID: 19,
		titles: []string{
			"EMERGENCY: Ballot box snatching at {pu_code}",
			"URGENT: Armed hoodlums attacked {pu_code} ({ward})",
		},
		bodies: []string{
			"Armed hoodlums stormed {pu_name} ({pu_code}) in {ward} Ward, {lga} LGA and attempted to snatch the ballot box. Premises dispersed.",
			"Critical security breach at {pu_code}: thugs seized ballot materials and chased voters away. Agent took cover at a safe distance.",
		},
	},
	{
		issueOptID: 3, statusOptID: 19,
		titles: []string{
			"URGENT: Thugs disrupting voting at {pu_code}",
			"EMERGENCY: Polling unit dispersed at {pu_code} ({ward})",
		},
		bodies: []string{
			"Group of political thugs invaded {pu_name} ({pu_code}) in {ward} Ward, intimidating voters and overturning tables. Voting suspended.",
			"Thugs disrupted accreditation at {pu_code} ({lga} LGA); INEC ad-hoc staff secured the BVAS device and retreated.",
		},
	},
	{
		issueOptID: 20, statusOptID: 20,
		titles: []string{
			"ALERT: Ballot stuffing & coercion at {pu_code}",
			"CRITICAL: Armed ballot stuffing at {pu_code} ({ward})",
		},
		bodies: []string{
			"Severe electoral malpractice at {pu_name} ({pu_code}) in {ward} Ward: armed individuals forced ballot stuffing while INEC staff evacuated.",
			"Polling unit {pu_code} ({lga} LGA) compromised by armed coercion and unauthorized thumbprinting; officials evacuated premises.",
		},
	},
	{
		issueOptID: 22, statusOptID: 21,
		titles: []string{
			"URGENT: Agents forced away & PU shut down at {pu_code}",
			"EMERGENCY: Security shut down {pu_code} ({ward})",
		},
		bodies: []string{
			"Party agents were threatened and forced out of {pu_name} ({pu_code}) in {ward} Ward; joint security patrol shut down the unit.",
			"Security agencies ordered immediate shutdown of {pu_code} ({lga} LGA) following severe intimidation of party agents and officials.",
		},
	},
}

var rescueRecoveries = []string{
	"Ward supervisor arrived at {pu_name} ({pu_code}) alongside the ward task force and mobile police patrol. Order restored and officials are returning to resume.",
	"Joint security reinforcement and {ward} Ward supervisor intervened at {pu_code} ({lga} LGA). Situation stabilized; INEC presiding officer is resetting the queue.",
	"Ward task force cleared hoodlums from the {pu_name} ({pu_code}) perimeter. BVAS and ballot box verified intact; preparing to resume voting.",
}

var rescueResumedTitles = []string{
	"Voting resumed under security at {pu_code}",
	"Order restored — accreditation back on at {pu_code} ({ward})",
	"Polls reopened with task force at {pu_code}",
}

var rescueResumedBodies = []string{
	"Following ward supervisor and security intervention, voting has resumed peacefully at {pu_name} ({pu_code}) in {ward} Ward, {lga} LGA.",
	"Accreditation and voting are back underway at {pu_code} under joint security watch. Voters have returned to the queue calmly.",
}

// --- Supervisor Phrase Pools ---
type supTpl struct {
	statusCatID int16
	statusSlug  string
	statusOptID int16
	issueOptID  *int16
	isEmergency bool
	hasMedia    bool
	titles      []string
	bodies      []string
}

var supMorningSteps = []supTpl{
	{
		statusCatID: 11, statusSlug: "logistics", statusOptID: 50, hasMedia: true,
		titles: []string{
			"RAC dispatch monitoring in {area} ({tier})",
			"INEC material rollout underway in {area}",
			"Early morning RAC check-in for {area}",
		},
		bodies: []string{
			"{tier} supervisor overseeing INEC material distribution and agent deployment across {area}, {state} State.",
			"Supervising sensitive material departure from the RAC in {area}. Agents across polling units are confirming arrival.",
		},
	},
	{
		statusCatID: 11, statusSlug: "logistics", statusOptID: 48, issueOptID: i16(32), hasMedia: false,
		titles: []string{
			"Minor RAC dispatch delay in {area}",
			"Material transport delay monitored in {area} ({tier})",
		},
		bodies: []string{
			"{tier} supervisor flagged slight vehicle delay at {area} RAC; coordinating with INEC logistics to get remaining materials to polling units.",
			"Tracking late dispatch of sensitive sheets in parts of {area}, {state} State. Most units now covered.",
		},
	},
}

var supFieldMonitoringSteps = []supTpl{
	{
		statusCatID: 10, statusSlug: "field_monitoring", statusOptID: 43, hasMedia: true,
		titles: []string{
			"Routine PU inspection across {area} ({tier})",
			"Field sweep across polling units in {area}",
		},
		bodies: []string{
			"Completed inspection tour of active polling units in {area}, {state} State. Queues are calm and agents are on post.",
			"{tier} supervisor visited multiple polling units in {area}; accreditation and BVAS verification are running peacefully.",
		},
	},
	{
		statusCatID: 10, statusSlug: "field_monitoring", statusOptID: 45, hasMedia: true,
		titles: []string{
			"Smooth voting verified across {area}",
			"Peaceful midday turnout in {area} ({tier})",
		},
		bodies: []string{
			"Midday monitoring across {area} confirms orderly queues, active party agents, and consistent BVAS performance.",
			"{tier} supervisor reports steady voter flow across {area}, {state} State with no major disruptions.",
		},
	},
	{
		statusCatID: 10, statusSlug: "field_monitoring", statusOptID: 46, issueOptID: i16(34), hasMedia: false,
		titles: []string{
			"Agent backup deployed in {area} ({tier})",
			"Field support coordinated in {area}",
		},
		bodies: []string{
			"{tier} supervisor deployed standby replacement support to cover an unreachable polling agent in {area}.",
			"Resolved agent connectivity and logistics gaps during field check across {area}, {state} State.",
		},
	},
}

var supCollationSequence = []supTpl{
	{
		statusCatID: 9, statusSlug: "collation_centre", statusOptID: 37, hasMedia: true,
		titles: []string{
			"Arrived at {area} {tier} Collation Centre",
			"Checked in at {area} Collation Centre ({form})",
		},
		bodies: []string{
			"{tier} supervisor arrived at {area} Collation Centre ({state} State) ahead of {form} collation setup.",
			"Accredited inside {area} {tier} Collation Centre; verifying collation hall readiness for incoming {form} sheets.",
		},
	},
	{
		statusCatID: 9, statusSlug: "collation_centre", statusOptID: 38, hasMedia: true,
		titles: []string{
			"Receiving results at {area} Collation Centre",
			"EC8A / {form} sheets arriving in {area}",
		},
		bodies: []string{
			"Presiding officers are arriving at {area} {tier} Collation Centre with sealed ballot boxes and signed EC8A results for {form} entry.",
			"{tier} supervisor cross-checking incoming unit results against agent duplicate copies at {area} Collation Centre.",
		},
	},
	{
		statusCatID: 9, statusSlug: "collation_centre", statusOptID: 39, hasMedia: true,
		titles: []string{
			"{form} collation in progress at {area}",
			"Live tallying underway at {area} ({tier})",
		},
		bodies: []string{
			"INEC collation officer is calling out and entering figures onto Form {form} at {area} Collation Centre in {state} State.",
			"{tier} collation is proceeding transparently at {area} with party supervisors and observers verifying each entry.",
		},
	},
	{
		statusCatID: 9, statusSlug: "collation_centre", statusOptID: 41, hasMedia: true,
		titles: []string{
			"{form} collation concluded & signed in {area}",
			"Collation completed at {area} ({tier})",
		},
		bodies: []string{
			"{tier} collation concluded peacefully at {area} Collation Centre. Form {form} signed, stamped, and duplicate copy secured.",
			"Final {form} summary announced and countersigned by party supervisors at {area}, {state} State.",
		},
	},
}

var supIncidentOptions = []supTpl{
	{
		statusCatID: 12, statusSlug: "security", statusOptID: 52, issueOptID: i16(25), isEmergency: true, hasMedia: true,
		titles: []string{
			"URGENT: Deploying ward task force to {area} flashpoint",
			"EMERGENCY: Thuggery & disruption reported in {area} ({tier})",
		},
		bodies: []string{
			"{tier} supervisor mobilized the rapid task force and mobile police team to intervene at a disrupted polling unit in {area}, {state} State.",
			"Severe thuggery reported near field points in {area}. {tier} supervisor coordinating immediate tactical security response.",
		},
	},
	{
		statusCatID: 12, statusSlug: "security", statusOptID: 54, issueOptID: i16(26), isEmergency: true, hasMedia: true,
		titles: []string{
			"ALERT: Security interference near {area} collation",
			"URGENT: Intimidation flagged in {area} ({tier})",
		},
		bodies: []string{
			"{tier} supervisor reported intimidation of party agents and observers near {area} Collation Centre ({state} State). Security leadership alerted.",
			"Attempted harassment of collation staff in {area}; {tier} supervisor demanding immediate perimeter reinforcement.",
		},
	},
	{
		statusCatID: 9, statusSlug: "collation_centre", statusOptID: 40, issueOptID: i16(37), isEmergency: true, hasMedia: true,
		titles: []string{
			"ALERT: {form} figure discrepancy disputed in {area}",
			"URGENT: Result alteration objected at {area} ({tier})",
		},
		bodies: []string{
			"{tier} supervisor formally objected at {area} Collation Centre after detecting mismatch between field EC8A copies and figures entered on {form}.",
			"Collation paused in {area}, {state} State following agent and supervisor objection over altered {form} entries.",
		},
	},
	{
		statusCatID: 11, statusSlug: "logistics", statusOptID: 49, issueOptID: i16(29), isEmergency: false, hasMedia: false,
		titles: []string{
			"Widespread BVAS slowdown across {area} ({tier})",
			"Technical support dispatched to {area} units",
		},
		bodies: []string{
			"{tier} supervisor escalated multiple BVAS biometric failures across {area}, {state} State; INEC RAC technicians dispatched.",
			"Coordinating replacement BVAS units with INEC officials for affected polling units in {area}.",
		},
	},
}

// makeStep constructs a single ScriptStep and resolves its issue_category_id when an issue option is set.
func makeStep(stepNum, offsetMin int, catID int16, slug string, optID *int16, issOptID *int16, isEmerg, hasMedia bool, title, msg string) sim.ScriptStep {
	var issCatID *int16
	if issOptID != nil {
		c := issueOptionCategoryID(*issOptID)
		issCatID = &c
	}
	return sim.ScriptStep{
		Step:             stepNum,
		OffsetMin:        offsetMin,
		StatusCategoryID: catID,
		StatusSlug:       slug,
		StatusOptionID:   optID,
		IssueCategoryID:  issCatID,
		IssueOptionID:    issOptID,
		IsEmergency:      isEmerg,
		HasMedia:         hasMedia,
		Title:            title,
		Message:          msg,
	}
}

// buildAgentGoodScript generates a smooth election-day timeline for a polling agent
// (arrival, setup, active voting with optional minor non-emergency issues, concluded, counting, and declared).
func buildAgentGoodScript(rng *rand.Rand, id int) sim.DayScript {
	steps := make([]sim.ScriptStep, 0, 15)
	offset := rng.Intn(25) // 07:30..07:55

	// Step 1: Just Arrived
	steps = append(steps, makeStep(
		len(steps)+1, offset, 1, "just_arrived", nil, nil, false, rng.Intn(100) < 70,
		pick(rng, arrivalTitles),
		pick(rng, arrivalOpenings)+" "+pick(rng, arrivalDetails),
	))

	// Step 2: Setup (1-2 updates)
	setupCount := 1
	if rng.Intn(100) < 35 {
		setupCount = 2
	}
	usedSetup := make(map[int]bool)
	for i := 0; i < setupCount; i++ {
		offset += 20 + rng.Intn(25)
		idx := rng.Intn(len(setupTemplates))
		for usedSetup[idx] {
			idx = rng.Intn(len(setupTemplates))
		}
		usedSetup[idx] = true
		tpl := setupTemplates[idx]
		steps = append(steps, makeStep(
			len(steps)+1, offset, 2, "not_started", i16(tpl.optID), nil, false, rng.Intn(100) < 60,
			pick(rng, tpl.titles), pick(rng, tpl.bodies),
		))
	}

	// Active voting (4 to 10 updates) with optional 1-2 non-emergency bumps
	activeCount := 4 + rng.Intn(7) // 4..10
	bumpIndex := -1
	if rng.Intn(100) < 35 {
		bumpIndex = 1 + rng.Intn(activeCount-1)
	}

	for i := 0; i < activeCount; i++ {
		offset += 22 + rng.Intn(20)
		if i == bumpIndex {
			iss := pick(rng, nonEmergIssues)
			steps = append(steps, makeStep(
				len(steps)+1, offset, iss.statusCatID, iss.statusSlug, i16(iss.statusOptID), i16(iss.issueOptID),
				false, rng.Intn(100) < 65,
				pick(rng, iss.titles), pick(rng, iss.bodies),
			))
			continue
		}
		tpl := pick(rng, activeTemplates)
		body := pick(rng, tpl.bodies)
		if rng.Intn(100) < 65 {
			body += " " + pick(rng, activeFollowups)
		}
		steps = append(steps, makeStep(
			len(steps)+1, offset, 3, "active", i16(tpl.optID), nil, false, rng.Intn(100) < 55,
			pick(rng, tpl.titles), body,
		))
	}

	// Concluded
	offset += 20 + rng.Intn(20)
	cTpl := pick(rng, concludedTemplates)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 6, "concluded", i16(cTpl.optID), nil, false, rng.Intn(100) < 60,
		pick(rng, cTpl.titles), pick(rng, cTpl.bodies),
	))

	// Counting & Sorting (1-2 updates)
	countingCount := 1 + rng.Intn(2)
	for i := 0; i < countingCount; i++ {
		offset += 25 + rng.Intn(25)
		cntTpl := countingTemplates[i%len(countingTemplates)]
		if countingCount == 1 {
			cntTpl = pick(rng, countingTemplates)
		}
		steps = append(steps, makeStep(
			len(steps)+1, offset, 7, "counting_sorting", i16(cntTpl.optID), nil, false, rng.Intn(100) < 75,
			pick(rng, cntTpl.titles), pick(rng, cntTpl.bodies),
		))
	}

	// Results Declared
	offset += 25 + rng.Intn(25)
	dTpl := pick(rng, declaredTemplates)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 8, "results_declared", i16(dTpl.optID), nil, false, rng.Intn(100) < 90,
		pick(rng, dTpl.titles), pick(rng, dTpl.bodies),
	))

	return sim.DayScript{
		ID:     id,
		ForWho: "agent",
		Kind:   sim.ScriptKindAgentGood,
		Steps:  steps,
	}
}

// buildAgentDisruptedAbandonedScript generates a timeline where a polling unit starts normally
// and then suffers an unresolved emergency disruption (no counting or result declaration).
func buildAgentDisruptedAbandonedScript(rng *rand.Rand, id int) sim.DayScript {
	steps := make([]sim.ScriptStep, 0, 8)
	offset := rng.Intn(25)

	// Arrival + Setup
	steps = append(steps, makeStep(
		len(steps)+1, offset, 1, "just_arrived", nil, nil, false, rng.Intn(100) < 65,
		pick(rng, arrivalTitles),
		pick(rng, arrivalOpenings)+" "+pick(rng, arrivalDetails),
	))

	offset += 25 + rng.Intn(20)
	sTpl := pick(rng, setupTemplates)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 2, "not_started", i16(sTpl.optID), nil, false, rng.Intn(100) < 55,
		pick(rng, sTpl.titles), pick(rng, sTpl.bodies),
	))

	// 1 to 4 active/minor-issue steps before disruption hits
	preSteps := 1 + rng.Intn(4)
	for i := 0; i < preSteps; i++ {
		offset += 25 + rng.Intn(25)
		if i == preSteps-1 && rng.Intn(100) < 40 {
			iss := pick(rng, nonEmergIssues)
			steps = append(steps, makeStep(
				len(steps)+1, offset, iss.statusCatID, iss.statusSlug, i16(iss.statusOptID), i16(iss.issueOptID),
				false, rng.Intn(100) < 60,
				pick(rng, iss.titles), pick(rng, iss.bodies),
			))
			continue
		}
		tpl := pick(rng, activeTemplates)
		steps = append(steps, makeStep(
			len(steps)+1, offset, 3, "active", i16(tpl.optID), nil, false, rng.Intn(100) < 50,
			pick(rng, tpl.titles), pick(rng, tpl.bodies),
		))
	}

	// Final step: Disrupted (abandoned / inconclusive — NO concluded/counting/results_declared)
	offset += 20 + rng.Intn(25)
	em := pick(rng, emergencyDisruptions)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 5, "disrupted", i16(em.statusOptID), i16(em.issueOptID), true, rng.Intn(100) < 85,
		pick(rng, em.titles), pick(rng, em.bodies),
	))

	return sim.DayScript{
		ID:     id,
		ForWho: "agent",
		Kind:   sim.ScriptKindAgentDisruptedAbandoned,
		Steps:  steps,
	}
}

// buildAgentDisruptedRescuedScript generates a timeline where a polling unit suffers an emergency
// disruption, is stabilized by a ward supervisor and task force, resumes voting, and declares results.
func buildAgentDisruptedRescuedScript(rng *rand.Rand, id int) sim.DayScript {
	steps := make([]sim.ScriptStep, 0, 12)
	offset := rng.Intn(25)

	// Arrival + Setup
	steps = append(steps, makeStep(
		len(steps)+1, offset, 1, "just_arrived", nil, nil, false, rng.Intn(100) < 65,
		pick(rng, arrivalTitles),
		pick(rng, arrivalOpenings)+" "+pick(rng, arrivalDetails),
	))

	offset += 25 + rng.Intn(20)
	sTpl := pick(rng, setupTemplates)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 2, "not_started", i16(sTpl.optID), nil, false, rng.Intn(100) < 55,
		pick(rng, sTpl.titles), pick(rng, sTpl.bodies),
	))

	// 1 to 3 active updates before emergency hits
	preActive := 1 + rng.Intn(3)
	for i := 0; i < preActive; i++ {
		offset += 25 + rng.Intn(25)
		tpl := pick(rng, activeTemplates)
		steps = append(steps, makeStep(
			len(steps)+1, offset, 3, "active", i16(tpl.optID), nil, false, rng.Intn(100) < 50,
			pick(rng, tpl.titles), pick(rng, tpl.bodies),
		))
	}

	// Emergency disruption hits
	offset += 20 + rng.Intn(20)
	em := pick(rng, emergencyDisruptions)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 5, "disrupted", i16(em.statusOptID), i16(em.issueOptID), true, rng.Intn(100) < 85,
		pick(rng, em.titles), pick(rng, em.bodies),
	))

	// Ward supervisor + ward task force rescue stabilizes the PU (brief suspension)
	offset += 20 + rng.Intn(20)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 4, "suspended", i16(16), nil, false, rng.Intn(100) < 75,
		"Ward supervisor & task force stabilized {pu_code}",
		pick(rng, rescueRecoveries),
	))

	// Resumed voting (2-4 active updates)
	postActive := 2 + rng.Intn(3)
	for i := 0; i < postActive; i++ {
		offset += 25 + rng.Intn(20)
		if i == 0 {
			steps = append(steps, makeStep(
				len(steps)+1, offset, 3, "active", i16(7), nil, false, rng.Intn(100) < 65,
				pick(rng, rescueResumedTitles), pick(rng, rescueResumedBodies),
			))
			continue
		}
		tpl := pick(rng, activeTemplates)
		steps = append(steps, makeStep(
			len(steps)+1, offset, 3, "active", i16(tpl.optID), nil, false, rng.Intn(100) < 55,
			pick(rng, tpl.titles), pick(rng, tpl.bodies),
		))
	}

	// Concluded -> Counting -> Declared
	offset += 25 + rng.Intn(20)
	cTpl := pick(rng, concludedTemplates)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 6, "concluded", i16(cTpl.optID), nil, false, rng.Intn(100) < 60,
		pick(rng, cTpl.titles), pick(rng, cTpl.bodies),
	))

	offset += 25 + rng.Intn(25)
	cntTpl := pick(rng, countingTemplates)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 7, "counting_sorting", i16(cntTpl.optID), nil, false, rng.Intn(100) < 75,
		pick(rng, cntTpl.titles), pick(rng, cntTpl.bodies),
	))

	offset += 25 + rng.Intn(25)
	dTpl := pick(rng, declaredTemplates)
	steps = append(steps, makeStep(
		len(steps)+1, offset, 8, "results_declared", i16(dTpl.optID), nil, false, rng.Intn(100) < 90,
		pick(rng, dTpl.titles), pick(rng, dTpl.bodies),
	))

	return sim.DayScript{
		ID:     id,
		ForWho: "agent",
		Kind:   sim.ScriptKindAgentDisruptedRescued,
		Steps:  steps,
	}
}

// buildSupervisorScript generates an election-day timeline for a supervisor (morning logistics,
// field monitoring sweeps, optional security/collation incident, and collation completion).
func buildSupervisorScript(rng *rand.Rand, id int, isIncident bool) sim.DayScript {
	steps := make([]sim.ScriptStep, 0, 9)
	offset := rng.Intn(20)

	// Morning RAC / Logistics
	mTpl := supMorningSteps[0]
	if isIncident && rng.Intn(100) < 40 {
		mTpl = supMorningSteps[1]
	}
	steps = append(steps, makeStep(
		len(steps)+1, offset, mTpl.statusCatID, mTpl.statusSlug, i16(mTpl.statusOptID), mTpl.issueOptID,
		mTpl.isEmergency, mTpl.hasMedia,
		pick(rng, mTpl.titles), pick(rng, mTpl.bodies),
	))

	// Field monitoring sweeps (2-3)
	sweeps := 2 + rng.Intn(2)
	for i := 0; i < sweeps; i++ {
		offset += 60 + rng.Intn(45)
		fTpl := pick(rng, supFieldMonitoringSteps)
		steps = append(steps, makeStep(
			len(steps)+1, offset, fTpl.statusCatID, fTpl.statusSlug, i16(fTpl.statusOptID), fTpl.issueOptID,
			fTpl.isEmergency, fTpl.hasMedia,
			pick(rng, fTpl.titles), pick(rng, fTpl.bodies),
		))
	}

	// If incident script, inject a supervisor security/task-force or collation dispute incident
	if isIncident {
		offset += 45 + rng.Intn(40)
		inc := pick(rng, supIncidentOptions)
		steps = append(steps, makeStep(
			len(steps)+1, offset, inc.statusCatID, inc.statusSlug, i16(inc.statusOptID), inc.issueOptID,
			inc.isEmergency, inc.hasMedia,
			pick(rng, inc.titles), pick(rng, inc.bodies),
		))
	}

	// Collation sequence
	for _, cTpl := range supCollationSequence {
		offset += 45 + rng.Intn(40)
		steps = append(steps, makeStep(
			len(steps)+1, offset, cTpl.statusCatID, cTpl.statusSlug, i16(cTpl.statusOptID), cTpl.issueOptID,
			cTpl.isEmergency, cTpl.hasMedia,
			pick(rng, cTpl.titles), pick(rng, cTpl.bodies),
		))
	}

	kind := sim.ScriptKindSupervisorGood
	if isIncident {
		kind = sim.ScriptKindSupervisorIncident
	}

	return sim.DayScript{
		ID:     id,
		ForWho: "supervisor",
		Kind:   kind,
		Steps:  steps,
	}
}

// writeGzipScripts serializes scripts as JSON and writes them with max gzip compression to path,
// returning the compressed file size in bytes.
func writeGzipScripts(path string, scripts []sim.DayScript) (int64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	gz, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return 0, err
	}
	enc := json.NewEncoder(gz)
	if err := enc.Encode(scripts); err != nil {
		_ = gz.Close()
		return 0, err
	}
	if err := gz.Close(); err != nil {
		return 0, err
	}
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// main parses generator flags, deterministically builds all five DayScript cohorts,
// and writes the gzipped JSON files to the simulation data directory.
func main() {
	var (
		outDir            string
		seed              int64
		agentGoodCount    int
		agentAbandonCount int
		agentRescueCount  int
		supGoodCount      int
		supIncidentCount  int
	)

	flag.StringVar(&outDir, "out", "internal/service/simulation/data", "Output directory for gzipped simulation script JSON files")
	flag.Int64Var(&seed, "seed", 20270225, "Deterministic PRNG seed")
	flag.IntVar(&agentGoodCount, "agent-good", 18000, "Number of agent_good scripts")
	flag.IntVar(&agentAbandonCount, "agent-abandoned", 4500, "Number of agent_disrupted_abandoned scripts")
	flag.IntVar(&agentRescueCount, "agent-rescued", 4500, "Number of agent_disrupted_rescued scripts")
	flag.IntVar(&supGoodCount, "sup-good", 2000, "Number of supervisor_good scripts")
	flag.IntVar(&supIncidentCount, "sup-incident", 1000, "Number of supervisor_incident scripts")
	flag.Parse()

	resolvedDir := outDir
	if _, err := os.Stat(resolvedDir); os.IsNotExist(err) {
		alt := filepath.Join("apps", "api", "internal", "service", "simulation", "data")
		if _, altErr := os.Stat(filepath.Dir(alt)); altErr == nil {
			resolvedDir = alt
		}
	}
	if err := os.MkdirAll(resolvedDir, 0755); err != nil {
		log.Fatalf("failed creating output dir %s: %v", resolvedDir, err)
	}

	started := time.Now()
	rng := rand.New(rand.NewSource(seed))
	nextID := 1

	buildBatch := func(n int, fn func(id int) sim.DayScript) []sim.DayScript {
		list := make([]sim.DayScript, n)
		for i := 0; i < n; i++ {
			list[i] = fn(nextID)
			nextID++
		}
		return list
	}

	outputs := []struct {
		filename string
		scripts  []sim.DayScript
	}{
		{"agent_good.json.gz", buildBatch(agentGoodCount, func(id int) sim.DayScript { return buildAgentGoodScript(rng, id) })},
		{"agent_disrupted_abandoned.json.gz", buildBatch(agentAbandonCount, func(id int) sim.DayScript { return buildAgentDisruptedAbandonedScript(rng, id) })},
		{"agent_disrupted_rescued.json.gz", buildBatch(agentRescueCount, func(id int) sim.DayScript { return buildAgentDisruptedRescuedScript(rng, id) })},
		{"supervisor_good.json.gz", buildBatch(supGoodCount, func(id int) sim.DayScript { return buildSupervisorScript(rng, id, false) })},
		{"supervisor_incident.json.gz", buildBatch(supIncidentCount, func(id int) sim.DayScript { return buildSupervisorScript(rng, id, true) })},
	}

	var totalSize int64
	var totalScripts int
	for _, out := range outputs {
		targetPath := filepath.Join(resolvedDir, out.filename)
		sz, err := writeGzipScripts(targetPath, out.scripts)
		if err != nil {
			log.Fatalf("failed writing %s: %v", targetPath, err)
		}
		totalSize += sz
		totalScripts += len(out.scripts)
		fmt.Printf("%-36s %6d scripts  %8.2f KB\n", out.filename, len(out.scripts), float64(sz)/1024.0)
	}

	fmt.Printf("Total: %d scripts in %.2f MB (%s)\n", totalScripts, float64(totalSize)/(1024.0*1024.0), time.Since(started).Round(time.Millisecond))
}
