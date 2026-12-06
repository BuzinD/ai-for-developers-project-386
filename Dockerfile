FROM node:24.15.0-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
COPY frontend/package.json frontend/package.json
RUN npm ci --workspace frontend
COPY frontend/ frontend/
RUN npm run build --workspace frontend

FROM golang:1.27.0-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY backend/ backend/
RUN CGO_ENABLED=0 go build -trimpath -o /server ./backend/cmd/server

FROM scratch
WORKDIR /app
COPY --from=backend /server ./server
COPY --from=frontend /src/frontend/dist/ ./frontend/
ENV FRONTEND_DIR=/app/frontend PORT=8080
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/server"]
