FROM python:3.11-slim
WORKDIR /app
COPY ai/requirements.txt .
RUN python -m pip install --no-cache-dir --upgrade pip==26.3.1 setuptools==84.1.0 && python -m pip install --no-cache-dir -r requirements.txt && python -m pip check
COPY ai/ai.py .
USER 65532
CMD ["uvicorn","ai:app","--host","0.0.0.0"]

