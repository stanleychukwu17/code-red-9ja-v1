package constants

// Election result verification statuses (mirrors DB CHECK constraint on polling_unit_results, collation_results, and inec_polling_unit_results).
const (
	ResultStatusSubmitted  = "submitted"
	ResultStatusAIVerified = "ai_verified"
	ResultStatusDisputed   = "disputed"
)

// Polling unit election outcomes (mirrors DB CHECK constraint on polling_unit_results and election_polling_unit_final_results).
const (
	PUOutcomeConcluded = "concluded"
	PUOutcomeDisrupted = "disrupted"
)

// Standardized disruption reason codes for disrupted polling units.
const (
	DisruptionCodeViolenceThugs                 = "violence_thugs"
	DisruptionCodeMaterialsSnatched             = "materials_snatched"
	DisruptionCodeBVASFailure                   = "bvas_failure"
	DisruptionCodeOfficialsAbsent               = "officials_absent"
	DisruptionCodeINECOfficialCancelledElection = "inec_official_cancelled_election"
	DisruptionCodeOther                         = "other"
)

// Standardized machine-readable codes stored in election_polling_unit_final_results.inec_mismatch_codes TEXT[].
const (
	INECMismatchCodeResultDisputed     = "inec_result_disputed"
	INECMismatchCodeDisruptedPUHasINEC = "disrupted_pu_has_inec_result"
	INECMismatchCodeBallotAccounting   = "ballot_accounting_mismatch"
	INECMismatchCodeVoteTotals         = "vote_totals_mismatch"
	INECMismatchCodePartyVotes         = "party_votes_mismatch"
)

// Standardized machine-readable dispute codes stored in dispute_codes TEXT[].
const (
	DisputeCodeAIExtractionFailed          = "ai_extraction_failed"
	DisputeCodeAIGeneratedImage            = "ai_generated_image"
	DisputeCodeInvalidEC8AForm             = "invalid_ec8a_form"
	DisputeCodeInvalidCollationForm        = "invalid_collation_form"
	DisputeCodeVoteArithmeticMismatch      = "vote_arithmetic_mismatch"
	DisputeCodeUsedBallotsMismatch         = "used_ballots_mismatch"
	DisputeCodeNoPartyScores               = "no_party_scores"
	DisputeCodePartySumMismatch            = "party_sum_mismatch"
	DisputeCodeOverVoting                  = "over_voting"
	DisputeCodeAccreditedExceedsRegistered = "accredited_exceeds_registered"
	DisputeCodeLowConfidence               = "low_confidence"
	DisputeCodeDeclaredVsExtractedMismatch = "declared_vs_extracted_mismatch"
)
