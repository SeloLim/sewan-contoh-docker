FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:3.21
# Reads CONTOH_RAHASIA during the build when the service has it, so a leak
# into the image would show up. Optional: a service without it still builds.
RUN --mount=type=secret,id=CONTOH_RAHASIA,required=false if [ -s /run/secrets/CONTOH_RAHASIA ]; then echo "rahasia terbaca saat build"; else echo "tanpa rahasia"; fi
COPY --from=build /app /app
USER 1000
EXPOSE 8080
CMD ["/app"]
