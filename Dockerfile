FROM golang:1.26-bookworm AS builder

WORKDIR /usr/src/api

COPY go.* ./

RUN go mod download && go mod verify

COPY . .

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

RUN go build -trimpath --ldflags="-s -w" -v -o /usr/local/bin/api ./cmd/api/main.go

# Usando uma imagem distroless para reduzir o tamanho da imagem e melhorar a segurança.
# Se usarmos FROM scratch aqui, a imagem não terá certificados CA (ca-certificates) e, portanto, chamadas HTTPS para serviços externos irão falhar.
# Uma imagem distroless contém ca-certificates, então podemos utilizá-la.
# Veja: https://github.com/GoogleContainerTools/distroless
# Também: https://github.com/GoogleContainerTools/distroless/tree/main/base

FROM gcr.io/distroless/static-debian12:latest-amd64

COPY --from=builder /usr/local/bin/api /usr/local/bin/api

CMD ["api"]
