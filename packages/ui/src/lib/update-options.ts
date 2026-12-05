// Standardized offline electoral update options and taxonomy
export type StatusOption = {
  id: number;
  name: string;
  sortOrder: number;
};

export type StatusCategory = {
  id: number;
  forWho?: "agent" | "supervisor";
  name: string;
  slug: string;
  description: string;
  color: string;
  sortOrder: number;
  options: StatusOption[];
};

export type IssueOption = {
  id: number;
  name: string;
  severity: "low" | "medium" | "high" | "critical";
  sortOrder: number;
  forWho?: "agent" | "supervisor";
};

export type IssueCategory = {
  id: number;
  name: string;
  slug: string;
  description: string;
  color: string;
  sortOrder: number;
  options: IssueOption[];
};

// Bundled static status categories and options for bulletproof offline usage
export const STATIC_STATUS_CATEGORIES: StatusCategory[] = [
  {
    id: 1,
    forWho: "agent",
    name: "Just Arrived",
    slug: "just_arrived",
    description: "Agent has physically reached the polling unit location",
    color: "sky",
    sortOrder: 1,
    options: [],
  },
  {
    id: 2,
    forWho: "agent",
    name: "Not Started",
    slug: "not_started",
    description: "Polling unit setup in progress or awaiting materials",
    color: "slate",
    sortOrder: 2,
    options: [
      { id: 1, name: "INEC officials arrived, setting up cubicle", sortOrder: 1 },
      { id: 2, name: "Awaiting arrival of INEC officials", sortOrder: 2 },
      { id: 3, name: "Awaiting distribution of materials from RAC", sortOrder: 3 },
      { id: 4, name: "Voter queue formation in progress", sortOrder: 4 },
      { id: 5, name: "Security officials present at post", sortOrder: 5 },
      { id: 6, name: "Other preparation activity", sortOrder: 6 },
    ],
  },
  {
    id: 3,
    forWho: "agent",
    name: "Active",
    slug: "active",
    description: "Accreditation and voting actively taking place",
    color: "emerald",
    sortOrder: 3,
    options: [
      { id: 7, name: "Smooth & peaceful voting", sortOrder: 1 },
      { id: 8, name: "High voter turnout (long queues)", sortOrder: 2 },
      { id: 9, name: "Low voter turnout", sortOrder: 3 },
      { id: 10, name: "Slow BVAS accreditation", sortOrder: 4 },
      { id: 11, name: "Elderly / pregnant / PWD priority voting observed", sortOrder: 5 },
      { id: 12, name: "Other voting observation", sortOrder: 6 },
    ],
  },
  {
    id: 4,
    forWho: "agent",
    name: "Suspended",
    slug: "suspended",
    description: "Voting paused temporarily due to weather, device, or crowd issues",
    color: "amber",
    sortOrder: 4,
    options: [
      { id: 13, name: "Awaiting BVAS technician or replacement device", sortOrder: 1 },
      { id: 14, name: "Awaiting ballot paper or material resupply", sortOrder: 2 },
      { id: 15, name: "Suspended due to rain or adverse weather", sortOrder: 3 },
      { id: 16, name: "Temporary pause to restore order in the queue", sortOrder: 4 },
      { id: 17, name: "Other suspension reason", sortOrder: 5 },
    ],
  },
  {
    id: 5,
    forWho: "agent",
    name: "Disrupted",
    slug: "disrupted",
    description: "Critical incident, violence, or security interruption",
    color: "red",
    sortOrder: 5,
    options: [
      { id: 18, name: "Voting halted due to violence or security threat", sortOrder: 1 },
      { id: 19, name: "Polling unit dispersed by crowd or hoodlums", sortOrder: 2 },
      { id: 20, name: "INEC ad-hoc officials evacuated from premises", sortOrder: 3 },
      { id: 21, name: "Polling unit shut down by security agencies", sortOrder: 4 },
      { id: 22, name: "Other disruption incident", sortOrder: 5 },
    ],
  },
  {
    id: 6,
    forWho: "agent",
    name: "Concluded",
    slug: "concluded",
    description: "Queue officially closed; voting finished for all voters",
    color: "blue",
    sortOrder: 6,
    options: [
      { id: 23, name: "Queue closed peacefully at cutoff time", sortOrder: 1 },
      { id: 24, name: "Last voter in queue has cast ballot", sortOrder: 2 },
      { id: 25, name: "Unused ballots cancelled and stamped", sortOrder: 3 },
      { id: 26, name: "Other conclusion note", sortOrder: 4 },
    ],
  },
  {
    id: 7,
    forWho: "agent",
    name: "Counting & Sorting",
    slug: "counting_sorting",
    description: "Ballot boxes opened; sorting and public counting underway",
    color: "purple",
    sortOrder: 7,
    options: [
      { id: 27, name: "Public sorting of ballots by party underway", sortOrder: 1 },
      { id: 28, name: "Public counting and ballot tallying", sortOrder: 2 },
      { id: 29, name: "Dispute over contested or rejected ballots", sortOrder: 3 },
      { id: 30, name: "Counting in darkness (no floodlights or lamps)", sortOrder: 4 },
      { id: 31, name: "Other counting observation", sortOrder: 5 },
    ],
  },
  {
    id: 8,
    forWho: "agent",
    name: "Results Declared",
    slug: "results_declared",
    description: "Official EC8A result announced, signed, and pasted",
    color: "teal",
    sortOrder: 8,
    options: [
      { id: 32, name: "EC8A form filled and signed by party agents", sortOrder: 1 },
      { id: 33, name: "EC8A pasted on wall for public view", sortOrder: 2 },
      { id: 34, name: "Result transmitted via BVAS / IReV", sortOrder: 3 },
      { id: 35, name: "INEC officials issued duplicate EC8A copies to all party agents", sortOrder: 4 },
      { id: 36, name: "Other declaration detail", sortOrder: 5 },
    ],
  },
  {
    id: 9,
    forWho: "supervisor",
    name: "Collation Centre",
    slug: "collation_centre",
    description: "RAC or Collation Centre activities, verification, and result declaration",
    color: "purple",
    sortOrder: 10,
    options: [
      { id: 37, name: "Arrived at collation centre", sortOrder: 1 },
      { id: 56, name: "INEC collation officials and security on ground", sortOrder: 2 },
      { id: 57, name: "Party agents accredited and seated at collation centre", sortOrder: 3 },
      { id: 58, name: "RAC material dispatch to polling units underway", sortOrder: 4 },
      { id: 38, name: "Receiving results (EC8A/B/C/D)", sortOrder: 5 },
      { id: 59, name: "Verifying EC8A sheets against BVAS / IReV uploads", sortOrder: 6 },
      { id: 39, name: "Collation in progress", sortOrder: 7 },
      { id: 40, name: "Result disputed / objections", sortOrder: 8 },
      { id: 60, name: "Recount or review of contested polling unit results", sortOrder: 9 },
      { id: 61, name: "Collation temporarily adjourned or paused", sortOrder: 10 },
      { id: 41, name: "Collation concluded (EC8B/C/E signed)", sortOrder: 11 },
      { id: 62, name: "Final totals announced and EC8B/C/E copies issued", sortOrder: 12 },
      { id: 42, name: "Other collation update", sortOrder: 13 },
    ],
  },
  {
    id: 10,
    forWho: "supervisor",
    name: "Field Monitoring",
    slug: "field_monitoring",
    description: "General inspection, agent coverage, and voting progress across polling units",
    color: "blue",
    sortOrder: 11,
    options: [
      { id: 43, name: "Routine PU inspection", sortOrder: 1 },
      { id: 63, name: "Confirming PU opening and INEC arrival across ward/LGA", sortOrder: 2 },
      { id: 64, name: "Verifying party agent check-in and coverage", sortOrder: 3 },
      { id: 45, name: "Smooth voting process", sortOrder: 4 },
      { id: 65, name: "High voter turnout / long queues observed", sortOrder: 5 },
      { id: 44, name: "Low voter turnout / quiet", sortOrder: 6 },
      { id: 66, name: "Checking BVAS accreditation speed and uptime", sortOrder: 7 },
      { id: 46, name: "Agent support / replacement", sortOrder: 8 },
      { id: 67, name: "Monitoring ballot sorting and public counting", sortOrder: 9 },
      { id: 68, name: "Collecting and verifying signed EC8A copies", sortOrder: 10 },
      { id: 69, name: "Escalated on-site field issue resolved", sortOrder: 11 },
      { id: 47, name: "Other field observation", sortOrder: 12 },
    ],
  },
  {
    id: 11,
    forWho: "supervisor",
    name: "Logistics",
    slug: "logistics",
    description: "Material shortages, BVAS, power, connectivity, or deployment issues",
    color: "amber",
    sortOrder: 12,
    options: [
      { id: 50, name: "Late arrival of INEC officials", sortOrder: 1 },
      { id: 70, name: "Delayed dispatch of sensitive materials from RAC", sortOrder: 2 },
      { id: 48, name: "Material shortage (ballots, EC8A)", sortOrder: 3 },
      { id: 71, name: "Missing or incomplete EC8A / EC8B / EC8C forms", sortOrder: 4 },
      { id: 49, name: "Widespread BVAS device failure", sortOrder: 5 },
      { id: 72, name: "BVAS replacement device or backup battery deployed", sortOrder: 6 },
      { id: 73, name: "Network / IReV upload outage across multiple units", sortOrder: 7 },
      { id: 74, name: "Power, lighting, or generator outage at PU or collation centre", sortOrder: 8 },
      { id: 51, name: "Other logistics issue", sortOrder: 9 },
    ],
  },
  {
    id: 12,
    forWho: "supervisor",
    name: "Security",
    slug: "security",
    description: "Violence, intimidation, access denial, or disruptions at PUs and collation centres",
    color: "red",
    sortOrder: 13,
    options: [
      { id: 52, name: "Violence / thuggery", sortOrder: 1 },
      { id: 75, name: "Armed hoodlums disrupting polling unit or collation centre", sortOrder: 2 },
      { id: 53, name: "Ballot / BVAS snatching", sortOrder: 3 },
      { id: 54, name: "Voter / agent intimidation", sortOrder: 4 },
      { id: 76, name: "Party supervisor or agent denied access to collation centre", sortOrder: 5 },
      { id: 77, name: "Security personnel absent or overwhelmed at post", sortOrder: 6 },
      { id: 78, name: "INEC officials or sensitive materials under threat / evacuated", sortOrder: 7 },
      { id: 79, name: "Security escort requested for result sheet transit", sortOrder: 8 },
      { id: 80, name: "Security agencies restoring order and securing perimeter", sortOrder: 9 },
      { id: 55, name: "Other security incident", sortOrder: 10 },
    ],
  },
];

// Bundled static issue categories and options for bulletproof offline usage
export const STATIC_ISSUE_CATEGORIES: IssueCategory[] = [
  {
    id: 1,
    name: "Security & Violence",
    slug: "violence",
    description: "Threats, physical altercations, intimidation, armed presence, or disruptions",
    color: "red",
    sortOrder: 1,
    options: [
      { id: 1, name: "Violence and fighting at the polling unit", severity: "critical", sortOrder: 1, forWho: "agent" },
      { id: 2, name: "Ballot box snatching or destruction", severity: "critical", sortOrder: 2, forWho: "agent" },
      { id: 3, name: "Thugs disrupting voting", severity: "critical", sortOrder: 3, forWho: "agent" },
      { id: 4, name: "Voter intimidation or harassment", severity: "high", sortOrder: 4, forWho: "agent" },
      { id: 5, name: "Security officials interfering/compromised", severity: "critical", sortOrder: 5, forWho: "agent" },
      { id: 6, name: "Security officials absent", severity: "high", sortOrder: 6, forWho: "agent" },
      { id: 7, name: "Other security incident", severity: "medium", sortOrder: 7, forWho: "agent" },
      { id: 25, name: "Violence or thuggery at collation centre", severity: "critical", sortOrder: 10, forWho: "supervisor" },
      { id: 26, name: "Security interference or intimidation during collation", severity: "critical", sortOrder: 11, forWho: "supervisor" },
      { id: 27, name: "Security officials absent at collation centre", severity: "high", sortOrder: 12, forWho: "supervisor" },
      { id: 28, name: "Other security incident at collation", severity: "medium", sortOrder: 13, forWho: "supervisor" },
    ],
  },
  {
    id: 2,
    name: "Technical & BVAS",
    slug: "technical",
    description: "BVAS biometric accreditation failures, hardware defects, or connectivity downtime",
    color: "amber",
    sortOrder: 2,
    options: [
      { id: 8, name: "BVAS malfunction or dead battery", severity: "high", sortOrder: 1, forWho: "agent" },
      { id: 9, name: "BVAS network / server transmission failure", severity: "high", sortOrder: 2, forWho: "agent" },
      { id: 10, name: "BVAS failing fingerprint or facial recognition", severity: "high", sortOrder: 3, forWho: "agent" },
      { id: 11, name: "Other technical equipment failure", severity: "medium", sortOrder: 4, forWho: "agent" },
      { id: 29, name: "Widespread BVAS failure across multiple polling units", severity: "critical", sortOrder: 10, forWho: "supervisor" },
      { id: 30, name: "IReV / result transmission failure at collation", severity: "high", sortOrder: 11, forWho: "supervisor" },
      { id: 31, name: "Other technical issue", severity: "medium", sortOrder: 12, forWho: "supervisor" },
    ],
  },
  {
    id: 3,
    name: "Logistics & Materials",
    slug: "logistics",
    description: "Delayed arrival of staff, ballot shortages, or missing election sensitive materials",
    color: "orange",
    sortOrder: 3,
    options: [
      { id: 12, name: "Late arrival of electoral materials", severity: "medium", sortOrder: 1, forWho: "agent" },
      { id: 13, name: "Shortage of ballot papers", severity: "high", sortOrder: 2, forWho: "agent" },
      { id: 14, name: "Missing result sheets (EC8A)", severity: "critical", sortOrder: 3, forWho: "agent" },
      { id: 15, name: "Polling unit relocated illegally", severity: "high", sortOrder: 4, forWho: "agent" },
      { id: 16, name: "Other logistical challenge", severity: "medium", sortOrder: 5, forWho: "agent" },
      { id: 32, name: "Delayed distribution of sensitive materials from RAC", severity: "high", sortOrder: 10, forWho: "supervisor" },
      { id: 33, name: "Collation delayed or suspended without reason", severity: "high", sortOrder: 11, forWho: "supervisor" },
      { id: 34, name: "Polling agent absent / unreachable at polling unit", severity: "high", sortOrder: 12, forWho: "supervisor" },
      { id: 35, name: "Other collation logistics issue", severity: "medium", sortOrder: 13, forWho: "supervisor" },
    ],
  },
  {
    id: 4,
    name: "Electoral Malpractice",
    slug: "malpractice",
    description: "Vote buying, underage voting, result manipulation, or procedural infractions",
    color: "purple",
    sortOrder: 4,
    options: [
      { id: 17, name: "Vote buying or selling observed", severity: "high", sortOrder: 1, forWho: "agent" },
      { id: 18, name: "Eligible voters prevented from voting", severity: "critical", sortOrder: 2, forWho: "agent" },
      { id: 19, name: "Underage voting observed", severity: "high", sortOrder: 3, forWho: "agent" },
      { id: 20, name: "Multiple voting or ballot stuffing", severity: "critical", sortOrder: 4, forWho: "agent" },
      { id: 21, name: "Result falsification attempt", severity: "critical", sortOrder: 5, forWho: "agent" },
      { id: 22, name: "Party agents denied access or forced away", severity: "high", sortOrder: 6, forWho: "agent" },
      { id: 23, name: "INEC presiding officer withheld agent copy of EC8A", severity: "critical", sortOrder: 7, forWho: "agent" },
      { id: 24, name: "Other electoral malpractice", severity: "medium", sortOrder: 8, forWho: "agent" },
      { id: 36, name: "Missing or altered EC8B / EC8C / EC8E collation sheet", severity: "critical", sortOrder: 10, forWho: "supervisor" },
      { id: 37, name: "Result falsification or figure alteration at collation", severity: "critical", sortOrder: 11, forWho: "supervisor" },
      { id: 38, name: "Party supervisors / agents denied access to collation centre", severity: "high", sortOrder: 12, forWho: "supervisor" },
      { id: 39, name: "INEC collation officer withheld duplicate EC8B / EC8C / EC8E copy", severity: "critical", sortOrder: 13, forWho: "supervisor" },
      { id: 40, name: "Other collation malpractice", severity: "medium", sortOrder: 14, forWho: "supervisor" },
    ],
  },
];
