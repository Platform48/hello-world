# hello-world-service

Hello World Service used for testing a proxy. Built with Go and Gin, designed to run on Google Cloud Run.

## Endpoints

| Method | Path      | Description          |
|--------|-----------|----------------------|
| GET    | `/`       | Returns `{"message":"Hello, World!"}` |
| GET    | `/health` | Returns `{"status":"ok"}` |

## Build and Push (manual)

Replace `REGION`, `PROJECT_ID`, and `IMAGE_NAME` with your values.

```bash
# Build for linux/amd64 (Cloud Run) and push in one step
docker buildx build \
  --platform linux/amd64 \
  -t REGION-docker.pkg.dev/PROJECT_ID/REPO/IMAGE_NAME:latest \
  --push \
  .
```

> **First-time setup** – if you haven't created a buildx builder yet, run:
> ```bash
> docker buildx create --use
> ```

### Authenticate Docker with Artifact Registry

```bash
gcloud auth configure-docker REGION-docker.pkg.dev
```

### Deploy to Cloud Run

```bash
gcloud run deploy IMAGE_NAME \
  --image REGION-docker.pkg.dev/PROJECT_ID/REPO/IMAGE_NAME:latest \
  --platform managed \
  --region REGION \
  --allow-unauthenticated
```

## Run locally

```bash
go run .
# or
docker run -p 8080:8080 REGION-docker.pkg.dev/PROJECT_ID/REPO/IMAGE_NAME:latest
```
BUMP 4
