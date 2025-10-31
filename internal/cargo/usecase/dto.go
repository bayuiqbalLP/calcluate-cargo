package usecase

import "encoding/json"

// Dispatch types from FE
type CalcType string

const (
	TypeInit                      CalcType = "INIT"
	TypeChangeGrossWeightOrPieces CalcType = "CHANGE_GW_OR_PCS"
	TypeChangeDimension           CalcType = "CHANGE_DIMENSION"
	TypeChangeModa                CalcType = "CHANGE_MODA"
)

// Wrapper: { "type": "...", "data": { ... } }
type Request struct {
	Type CalcType        `json:"type" validate:"required"`
	Data json.RawMessage `json:"data" validate:"required"`
}

/*
INIT / ADD_PIECE / REMOVE_PIECE
- Uses reweigh baselines + policy flag.
*/
type InitPayload struct {
	TotalPieces int `json:"total_pieces" validate:"required,min=1"`
	Length      int `json:"length" validate:"required,min=1"`
	Width       int `json:"width" validate:"required,min=1"`

	// Policy & baseline
	Divider                 float64 `json:"divider"`              // default 5000 if 0
	MinVolumePerPiece       float64 `json:"min_volume_per_piece"` // default 10 if 0
	IsMinimumVolumePerPiece bool    `json:"is_minimum_volume_per_piece"`

	VolumeWeightReweigh     float64 `json:"volume_weight_reweigh" validate:"required"`
	ChargeableWeightReweigh float64 `json:"chargeable_weight_reweigh"`
	CurrentGrossWeight      float64 `json:"current_gross_weight"` // optional
}

/*
CHANGE_GW_OR_PCS
- Triggered when gross weight or total pieces changes.
*/
type ChangeGwOrPcsPayload struct {
	GrossWeight float64 `json:"gross_weight" validate:"required,gt=0"`
	TotalPieces int     `json:"total_pieces" validate:"required,min=1"`
	Length      int     `json:"length" validate:"required,min=1"`
	Width       int     `json:"width" validate:"required,min=1"`

	Divider                 float64 `json:"divider"`
	MinVolumePerPiece       float64 `json:"min_volume_per_piece"`
	IsMinimumVolumePerPiece bool    `json:"is_minimum_volume_per_piece"`

	ChargeableWeightReweigh float64 `json:"chargeable_weight_reweigh"`
}

/*
CHANGE_DIMENSION
- Triggered when user edits dimensions (L/W/H).
*/
type ChangeDimensionPayload struct {
	Length      int     `json:"length" validate:"required,min=1"`
	Width       int     `json:"width" validate:"required,min=1"`
	Height      int     `json:"height" validate:"required,min=1"`
	TotalPieces int     `json:"total_pieces" validate:"required,min=1"`
	GrossWeight float64 `json:"gross_weight" validate:"required,gt=0"`

	Divider                 float64 `json:"divider"`
	IsMinimumVolumePerPiece bool    `json:"is_minimum_volume_per_piece"`
	ChargeableWeightReweigh float64 `json:"chargeable_weight_reweigh"`
}

type ChangeModaPayload struct {
	Length      int     `json:"length" validate:"required,min=1"`
	Width       int     `json:"width" validate:"required,min=1"`
	Height      int     `json:"height" validate:"required,min=1"`
	TotalPieces int     `json:"total_pieces" validate:"required,min=1"`
	GrossWeight float64 `json:"gross_weight" validate:"required,gt=0"`

	Divider                 float64 `json:"divider"`
	IsMinimumVolumePerPiece bool    `json:"is_minimum_volume_per_piece"`
	ChargeableWeightReweigh float64 `json:"chargeable_weight_reweigh"`
}
