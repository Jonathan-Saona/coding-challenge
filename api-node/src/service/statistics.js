function calculateStatistics(matrices) {
    const values = [];

    for (const matrix of matrices) {
        for (const row of matrix) {
            for (const value of row) {
                values.push(value);
            }
        }
    }

    if (values.length === 0) {
        throw new Error("No se recibieron datos");
    }

    const sum = values.reduce((total, value) => total + value, 0);

    const max = Math.max(...values);
    const min = Math.min(...values);
    const average = sum / values.length;

    const diagonal = matrices.map(isDiagonalMatrix);

    return {
        max,
        min,
        average,
        sum,
        diagonal
    };
}

function isDiagonalMatrix(matrix) {
    const rows = matrix.length;

    if (rows === 0) {
        return false;
    }

    const columns = matrix[0].length;

    if (rows !== columns) {
        return false;
    }

    for (let i = 0; i < rows; i++) {
        for (let j = 0; j < columns; j++) {
            if (i !== j && matrix[i][j] !== 0) {
                return false;
            }
        }
    }

    return true;
}

module.exports = {
    calculateStatistics
};