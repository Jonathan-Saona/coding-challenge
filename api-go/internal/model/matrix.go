package model

type MatrixRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

type QRResponse struct {
	Q [][]float64 `json:"q"`
	R [][]float64 `json:"r"`
}

type StatisticsRequest struct {
	Matrices [][][]float64 `json:"matrices"`
}

type StatisticsResponse struct {
	Max      float64 `json:"max"`
	Min      float64 `json:"min"`
	Average  float64 `json:"average"`
	Sum      float64 `json:"sum"`
	Diagonal []bool    `json:"diagonal"`
}