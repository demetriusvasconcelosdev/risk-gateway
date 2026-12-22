from pathlib import Path
from fastapi import FastAPI
from fastapi.responses import FileResponse

app = FastAPI(
    title="Radar • Pagamentos",
    version="1.0.0",
    swagger_ui_parameters={"defaultModelsExpandDepth": -1},
)


@app.get("/", include_in_schema=False)
def home():
    return FileResponse(Path(__file__).with_name("index.html"))


@app.get("/health", tags=["Operação"], summary="Verificar processo")
def health():
    return {"status": "ok"}
