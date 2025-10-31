package usecase

import (
	"encoding/json"
	"errors"
	"strings"

	"calculate_cargo/pkg/cargo"

	"github.com/go-playground/validator/v10"
)

type Service interface {
	Calculate(req Request) (cargo.Result, error)
}

type service struct{ validate *validator.Validate }

func NewService() Service { return &service{validate: validator.New()} }

func (s *service) Calculate(req Request) (cargo.Result, error) {
	if err := s.validate.Struct(req); err != nil {
		return cargo.Result{}, err
	}

	switch strings.ToUpper(string(req.Type)) {

	case string(TypeInit):
		var p InitPayload
		if err := json.Unmarshal(req.Data, &p); err != nil {
			return cargo.Result{}, err
		}
		if err := s.validate.Struct(p); err != nil {
			return cargo.Result{}, err
		}

		in := cargo.Input{
			TotalPieces:             p.TotalPieces,
			Length:                  p.Length,
			Width:                   p.Width,
			Divider:                 pickOr(p.Divider, cargo.DefaultDivider),
			MinVolumePerPiece:       pickOr(p.MinVolumePerPiece, cargo.DefaultMinVolumePerPiece),
			IsMinimumVolumePerPiece: p.IsMinimumVolumePerPiece,

			VolumeWeightReweigh:     p.VolumeWeightReweigh,
			ChargeableWeightReweigh: p.ChargeableWeightReweigh,
			CurrentGrossWeight:      p.CurrentGrossWeight,
		}
		return cargo.CalculateInit(in), nil

	case string(TypeChangeGrossWeightOrPieces):
		var p ChangeGwOrPcsPayload
		if err := json.Unmarshal(req.Data, &p); err != nil {
			return cargo.Result{}, err
		}
		if err := s.validate.Struct(p); err != nil {
			return cargo.Result{}, err
		}

		in := cargo.Input{
			GrossWeight:             p.GrossWeight,
			TotalPieces:             p.TotalPieces,
			Length:                  p.Length,
			Width:                   p.Width,
			Divider:                 pickOr(p.Divider, cargo.DefaultDivider),
			MinVolumePerPiece:       pickOr(p.MinVolumePerPiece, cargo.DefaultMinVolumePerPiece),
			IsMinimumVolumePerPiece: p.IsMinimumVolumePerPiece,
			ChargeableWeightReweigh: p.ChargeableWeightReweigh,
		}
		return cargo.CalculateChangeGrossWeightOrPieces(in), nil

	case string(TypeChangeDimension):
		var p ChangeDimensionPayload
		if err := json.Unmarshal(req.Data, &p); err != nil {
			return cargo.Result{}, err
		}
		if err := s.validate.Struct(p); err != nil {
			return cargo.Result{}, err
		}

		in := cargo.Input{
			GrossWeight:             p.GrossWeight,
			TotalPieces:             p.TotalPieces,
			Length:                  p.Length,
			Width:                   p.Width,
			Height:                  p.Height,
			Divider:                 pickOr(p.Divider, cargo.DefaultDivider),
			IsMinimumVolumePerPiece: p.IsMinimumVolumePerPiece,
			ChargeableWeightReweigh: p.ChargeableWeightReweigh,
		}
		return cargo.CalculateChangeDimension(in), nil
	case string(TypeChangeModa):
		var p ChangeModaPayload
		if err := json.Unmarshal(req.Data, &p); err != nil {
			return cargo.Result{}, err
		}
		if err := s.validate.Struct(p); err != nil {
			return cargo.Result{}, err
		}

		in := cargo.Input{
			GrossWeight:             p.GrossWeight,
			TotalPieces:             p.TotalPieces,
			Length:                  p.Length,
			Width:                   p.Width,
			Height:                  p.Height,
			Divider:                 pickOr(p.Divider, cargo.DefaultDivider),
			IsMinimumVolumePerPiece: p.IsMinimumVolumePerPiece,
			ChargeableWeightReweigh: p.ChargeableWeightReweigh,
		}
		return cargo.CalculateChangeModa(in), nil

	default:
		return cargo.Result{}, errors.New("unknown type: use INIT | ADD_PIECE | REMOVE_PIECE | CHANGE_GW_OR_PCS | CHANGE_DIMENSION")
	}
}

func pickOr(v, def float64) float64 {
	if v > 0 {
		return v
	}
	return def
}
