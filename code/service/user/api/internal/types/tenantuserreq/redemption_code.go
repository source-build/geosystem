package tenantuserreq

type ExchangeRedemptionCodeRequest struct {
	Code string `json:"code" validate:"required,max=32"`
}
