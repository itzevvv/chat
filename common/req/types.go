package req

type Join struct {
	Did string `json:"did"`
}

type JoinResponse struct {
	Challenge string `json:"challenge"`
}

type JoinConfirm struct {
	Did string `json:"did"`
	// Sig = HashSign(Did + Challenge)
	Sig string `json:"sig"`
}
