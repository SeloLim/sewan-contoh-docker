FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:3.21
# Uses the secret during the build, so a leak into the image would show up.
RUN --mount=type=secret,id=CONTOH_RAHASIA test -s /run/secrets/CONTOH_RAHASIA && echo "rahasia terbaca saat build"
COPY --from=build /app /app
USER 1000
EXPOSE 8080
CMD ["/app"]
