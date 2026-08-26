FROM golang:1.23.12
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
WORKDIR /src
COPY . .
EXPOSE 8080
CMD ["go", "run", "-mod=vendor", "./cmd/steelpickle", "-addr", ":8080", "-data", "/data", "-web", "/src/web"]
