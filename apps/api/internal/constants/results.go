package constants

// Election result verification statuses (mirrors DB CHECK constraint on polling_unit_results, collation_results, and inec_polling_unit_results).
const (
	ResultStatusSubmitted  = "submitted"
	ResultStatusAIVerified = "ai_verified"
	ResultStatusConfirmed  = "confirmed"
	ResultStatusDisputed   = "disputed"
	ResultStatusNullified  = "nullified"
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

// Standardized machine-readable dispute codes stored in dispute_codes TEXT[].
const (
	DisputeCodeAIExtractionFailed          = "ai_extraction_failed"
	DisputeCodeAIGeneratedImage            = "ai_generated_image"
	DisputeCodeInvalidEC8AForm             = "invalid_ec8a_form"
	DisputeCodeVoteArithmeticMismatch      = "vote_arithmetic_mismatch"
	DisputeCodeUsedBallotsMismatch         = "used_ballots_mismatch"
	DisputeCodeNoPartyScores               = "no_party_scores"
	DisputeCodePartySumMismatch            = "party_sum_mismatch"
	DisputeCodeOverVoting                  = "over_voting"
	DisputeCodeAccreditedExceedsRegistered = "accredited_exceeds_registered"
	DisputeCodeLowConfidence               = "low_confidence"
)
