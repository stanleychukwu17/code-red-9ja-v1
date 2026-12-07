export type OperationalQueryInput = {
  electionGroupId?: number;
  stateId?: number;
  selectorType?: string;
  senatorialDistrictId?: number;
  federalConstituencyId?: number;
  stateConstituencyId?: number;
  lgaId?: number;
  wardId?: number;
  pollingUnitId?: number;
  limit?: number;
  cursor?: string | number;
};

const PARAM_KEY_MAP: [keyof OperationalQueryInput, string][] = [
  ["electionGroupId", "election_group_id"],
  ["stateId", "state_id"],
  ["selectorType", "selector_type"],
  ["senatorialDistrictId", "senatorial_district_id"],
  ["federalConstituencyId", "federal_constituency_id"],
  ["stateConstituencyId", "state_constituency_id"],
  ["lgaId", "lga_id"],
  ["wardId", "ward_id"],
  ["pollingUnitId", "polling_unit_id"],
  ["limit", "limit"],
  ["cursor", "cursor"],
];

/**
 * Converts operational filter fields into URLSearchParams for backend API calls.
 */
export function buildOperationalQueryParams(
  data: OperationalQueryInput,
  extra?: Record<string, string | number | boolean | undefined>,
): URLSearchParams {
  const params = new URLSearchParams();

  for (const [field, queryKey] of PARAM_KEY_MAP) {
    const val = data[field];
    if (val !== undefined && val !== "") {
      params.append(queryKey, String(val));
    }
  }

  if (extra) {
    for (const [key, val] of Object.entries(extra)) {
      if (val !== undefined && val !== "") {
        params.append(key, String(val));
      }
    }
  }

  return params;
}
