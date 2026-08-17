const express = require("express");

const { processStatistics } = require("./handler/statistics");

const app = express();

app.use(express.json());

app.get("/", (req, res) => {
    res.json({
        message: "API Node.js funcionando"
    });
});

app.post("/statistics", processStatistics);

const PORT = 3001;

app.listen(PORT, () => {
    console.log(`Servidor iniciado en http://localhost:${PORT}`);
});