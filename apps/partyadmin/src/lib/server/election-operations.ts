export type SupervisorItem = {
  id: number;
  name: string;
  avatar?: string;
};

export type OperationsUnitItem = {
  id: number | string;
  name: string;
  code?: string;
  agents_at_pu?: string;
  pu_agents_in_attendance?: number;
  pu_agents_count?: number;
  avg_agent_arrival_time?: string;
  election_started_in?: string;
  election_ended_in?: string;
  avg_ele_start_time?: string;
  avg_ele_end_time?: string;
  updates_given?: number;
  reports_given?: number;
  reported_pus?: number;
  pus_with_updates?: number;
  avg_update_time_interval?: string;
  results_uploaded?: number;
  results_expected?: string | number;
  pus_with_all_results?: number;
  pus_with_1_agent?: string;
  total_agents?: string;
  total_pus?: number;
  overall_readiness?: number;
  uploaded_all_results?: boolean;
  supervisors?: SupervisorItem[];
  pu_agents?: SupervisorItem[];
};

export type OperationsBreakdownResponse = {
  total: number;
  unit_title: string;
  unit_type: string;
  supervisor_title?: string;
  units: OperationsUnitItem[];
};
