const { calculateStatistics } = require("../service/statistics");

function processStatistics(req, res) {
    try {
        const { matrices } = req.body;

        if (!Array.isArray(matrices)) {
            return res.status(400).json({
                error: "El campo 'matrices' debe ser un array"
            });
        }

        const statistics = calculateStatistics(matrices);

        return res.json(statistics);
    } catch (error) {
        return res.status(400).json({
            error: error.message
        });
    }
}

module.exports = {
    processStatistics
};