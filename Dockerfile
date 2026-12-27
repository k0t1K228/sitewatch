FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /sitewatch .

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /sitewatch /sitewatch
COPY sites.txt /sites.txt
EXPOSE 9900
ENTRYPOINT ["/sitewatch"]
CMD ["-listen", ":9900", "-f", "/sites.txt"]