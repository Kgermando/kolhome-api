FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -tags nodynamic -trimpath -ldflags="-s -w" -o /kolhome-api .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /kolhome-api /kolhome-api
EXPOSE 8090
ENTRYPOINT ["/kolhome-api"]
