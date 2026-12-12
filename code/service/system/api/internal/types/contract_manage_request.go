package types

type CommonContractTemplateRequest struct {
	ContractType    uint8  `json:"contract_type" validate:"required"`
	ContractName    string `json:"contract_name" validate:"required,max=32"`
	ContractContent string `json:"contract_content"`
}

type QueryContractTemplateRequest struct {
	ContractName string `form:"contract_name"`
	Owner        bool   `form:"owner"`
	Status       uint8  `form:"status"`
}

type EnableOrDisableContractTemplateRequest struct {
	Id      uint  `json:"id"`
	Operate uint8 `json:"operate" validate:"required,oneof=1 2"`
}
