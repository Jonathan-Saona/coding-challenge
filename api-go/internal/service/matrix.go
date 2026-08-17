package service

import (
	"errors"
	"math"
)

func QRDecomposition(matrix [][]float64) ([][]float64, [][]float64, error) {
	if len(matrix) == 0 {
		return nil, nil, errors.New("la matriz no puede estar vacía")
	}

	rows := len(matrix)
	cols := len(matrix[0])

	if cols == 0 {
		return nil, nil, errors.New("la matriz no puede tener filas vacías")
	}

	// Verificar que la matriz sea rectangular.
	for i := range matrix {
		if len(matrix[i]) != cols {
			return nil, nil, errors.New("la matriz debe ser rectangular")
		}
	}

	k := rows
	if cols < k {
		k = cols
	}

	// Q tendrá dimensiones rows x k.
	Q := make([][]float64, rows)
	for i := range Q {
		Q[i] = make([]float64, k)
	}

	// R tendrá dimensiones k x cols.
	R := make([][]float64, k)
	for i := range R {
		R[i] = make([]float64, cols)
	}

	// Copia de las columnas de A.
	columns := make([][]float64, cols)

	for j := 0; j < cols; j++ {
		columns[j] = make([]float64, rows)

		for i := 0; i < rows; i++ {
			columns[j][i] = matrix[i][j]
		}
	}

	for j := 0; j < k; j++ {
		for i := 0; i < rows; i++ {
			Q[i][j] = columns[j][i]
		}

		norm := vectorNorm(Q, j)

		if norm < 1e-12 {
			return nil, nil, errors.New("la matriz no tiene rango suficiente para realizar la factorización QR")
		}

		R[j][j] = norm

		for i := 0; i < rows; i++ {
			Q[i][j] /= norm
		}

		for next := j + 1; next < cols; next++ {
			dot := 0.0

			for i := 0; i < rows; i++ {
				dot += Q[i][j] * columns[next][i]
			}

			R[j][next] = dot

			for i := 0; i < rows; i++ {
				columns[next][i] -= dot * Q[i][j]
			}
		}
	}

	return Q, R, nil
}

func vectorNorm(Q [][]float64, column int) float64 {
	sum := 0.0

	for i := range Q {
		sum += Q[i][column] * Q[i][column]
	}

	return math.Sqrt(sum)
}