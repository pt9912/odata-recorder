# Dockerfile — Build und Test des OData Recorder in Stufen.
# Das Eingangs-Image ist per Digest gepinnt; eine Anhebung ist ein bewusster Commit.
# Netz braucht nur die Stufe deps; alle Stufen danach laufen mit `RUN --network=none`.

# Das Image der Stufe lint kommt aus harness/mk/lint-profil.mk (Build-Argument LINT_IMAGE), das
# der Stufe race aus harness/mk/go-gates.mk (RACE_IMAGE).
ARG LINT_IMAGE=scratch
ARG A_CHECK_IMAGE=scratch
ARG D_CHECK_IMAGE=scratch
ARG RACE_IMAGE=scratch

# --- deps: Module aus go.mod und go.sum (go.sum entsteht mit der ersten Abhängigkeit),
# `go mod verify` prüft sie dagegen; /go/pkg/mod liegt auch ohne Abhängigkeit. Die Stufe und alle von ihr abgeleiteten laufen auf der Plattform
# des Bau-Hosts.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a5910f31396cd4d89662f56c68b3ae31d374308270a1c3bd96672ee5ed43414 AS deps
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=readonly
COPY go.mod go.sum* ./
RUN go mod download && go mod verify && mkdir -p /go/pkg/mod

# --- source: der Quellstand aus src/ und tests/ (go.mod liegt aus deps schon da) und das Benutzerhandbuch,
# das der Test der Kurzhilfe in src/bootstrap liest (SPEC-138 Nr. 12 a).
FROM deps AS source
COPY src ./src
COPY tests ./tests
COPY docs/user/benutzerhandbuch.md ./docs/user/benutzerhandbuch.md

# --- pruefung: das Programm aus tools/pruefung trägt die Prüfungen der Stufen test, build, race und
# handbuch (SPEC-036, SPEC-122, SPEC-200). Es wird geprüft (gofmt, vet, Test) und gebaut.
FROM deps AS pruefung
WORKDIR /pf
COPY tools/pruefung ./
RUN --network=none f="$(gofmt -l .)" && { [ -z "$f" ] || { echo "nicht gofmt-formatiert:"; echo "$f"; exit 1; }; } \
 && go vet ./... && go test ./... && go build -trimpath -buildvcs=false -o /out/pruefung .

# --- groessenmarke: das Programm aus tools/groessenmarke rechnet und prüft die Größenmarke eines
# Slice-Plans (SPEC-128). Es wird geprüft (gofmt, vet, Test) und gebaut; das Ziel `make groessenmarke`
# führt es aus dieser Stufe aus, ohne Netz und ohne Mount.
FROM deps AS groessenmarke
WORKDIR /gm
COPY tools/groessenmarke ./
RUN --network=none f="$(gofmt -l .)" && { [ -z "$f" ] || { echo "nicht gofmt-formatiert:"; echo "$f"; exit 1; }; } \
 && go vet ./... && go test ./... && go build -trimpath -buildvcs=false -o /usr/local/bin/groessenmarke .
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/groessenmarke"]

# --- zeichen: das Programm aus tools/zeichen sucht in den Dateien eines Arbeitsbaums nach Zeichen, die dort
# nicht hingehören (SPEC-233). Es wird geprüft (gofmt, vet, Test) und gebaut; das Ziel `make zeichen-check`
# führt es aus dieser Stufe aus, ohne Netz und ohne Mount.
FROM deps AS zeichen
WORKDIR /zc
COPY tools/zeichen ./
RUN --network=none f="$(gofmt -l .)" && { [ -z "$f" ] || { echo "nicht gofmt-formatiert:"; echo "$f"; exit 1; }; } \
 && go vet ./... && go test ./... && go build -trimpath -buildvcs=false -o /usr/local/bin/zeichen .
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/zeichen"]

# --- katalog-bin: das Programm aus tools/katalog hält die Kataloge der Fehlercodes, der Schlüssel und der Kommandos
# gegen die Spezifikation und das Handbuch (SPEC-201). Es wird geprüft (gofmt, vet, Test) und gebaut; die Stufe
# katalog fährt es.
FROM deps AS katalog-bin
WORKDIR /kat
COPY tools/katalog ./
RUN --network=none f="$(gofmt -l .)" && { [ -z "$f" ] || { echo "nicht gofmt-formatiert:"; echo "$f"; exit 1; }; } \
 && go vet ./... && go test ./... && go build -trimpath -buildvcs=false -o /usr/local/bin/katalog .
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/katalog"]

# --- katalog: die Dateien, die das Programm liest, unter einer eigenen Wurzel (SPEC-201 Nr. 10 a); der RUN ist rot,
# wenn das Programm einen Befund oder Eingabefehler meldet. Das Ziel `make katalog-check` baut diese Stufe ohne
# Netz und ohne Mount.
FROM katalog-bin AS katalog
WORKDIR /katalog
COPY src/hexagon/model/fehler.go src/hexagon/model/fehler.go
COPY spec/spezifikation.md spec/spezifikation.md
COPY harness/katalog-ausnahmen.txt harness/katalog-ausnahmen.txt
COPY docs/user/benutzerhandbuch.md docs/user/benutzerhandbuch.md
COPY src/bootstrap/konfig*.go src/bootstrap/
COPY src/adapters/driving/cli/cli.go src/adapters/driving/cli/cli.go
RUN --network=none katalog /katalog

# --- test: Formatierung (gofmt nennt die nicht formatierten Dateien), vet und
# Unit-Tests, gefahren von pruefung.
FROM source AS test
COPY --from=pruefung /out/pruefung /usr/local/bin/pruefung
RUN --network=none pruefung test /src

# --- build: das Binary für die Zielplattform, reproduzierbar (-trimpath, ohne
# VCS-Stempel); pruefung prüft Version und -trimpath.
FROM source AS build
COPY --from=pruefung /out/pruefung /usr/local/bin/pruefung
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
RUN --network=none GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -buildvcs=false \
      -ldflags="-s -w -X main.version=$VERSION" \
      -o /out/odata-recorder ./src/bootstrap/main
RUN --network=none pruefung build /out/odata-recorder "$VERSION"

# --- binaries-bau: die vier Binaries des Release (SPEC-218 Nr. 5 d) für linux und darwin, je amd64 und arm64; dieselben Flags wie die
# Stufe build, statisch, ohne Netz. Sie werden nicht ausgeführt.
FROM source AS binaries-bau
ARG VERSION=dev
RUN --network=none set -eu; for plattform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do \
      CGO_ENABLED=0 GOOS=${plattform%/*} GOARCH=${plattform#*/} go build -trimpath -buildvcs=false \
        -ldflags="-s -w -X main.version=$VERSION" \
        -o /out/odata-recorder-${plattform%/*}-${plattform#*/} ./src/bootstrap/main; \
    done

# --- binaries: allein die vier Dateien, zum Export mit `--output` (`make release-binaries`).
FROM scratch AS binaries
COPY --from=binaries-bau /out/ /

# --- image-verzeichnisse: die zwei leeren Verzeichnisse des Laufzeit-Image mit ihren Rechten (SPEC-322 Nr. 2), je unter einem eigenen
# Elternverzeichnis: COPY übernimmt die Rechte der Einträge eines Verzeichnisses, nicht die des kopierten Verzeichnisses selbst.
FROM deps AS image-verzeichnisse
RUN --network=none mkdir -p /leer/data/data /leer/tmp/tmp && chmod 0700 /leer/data/data && chmod 1777 /leer/tmp/tmp

# --- image: das Laufzeit-Image (SPEC-322): leere Basis, das Binary der Stufe build, die Vertrauensanker aus deps, /tmp und /data für
# den Nutzer 65532. Die Stufe hat keinen RUN-Schritt. `make image` und `make test-image` bauen sie (SPEC-323).
FROM scratch AS image
ARG VERSION=dev
LABEL org.opencontainers.image.source="https://github.com/pt9912/odata-recorder" \
      org.opencontainers.image.version="$VERSION" \
      org.opencontainers.image.licenses="MIT"
COPY --from=build /out/odata-recorder /odata-recorder
COPY --from=deps /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=image-verzeichnisse /leer/tmp/ /
COPY --from=image-verzeichnisse --chown=65532:65532 /leer/data/ /
ENV DATA_DIR=/data
USER 65532:65532
ENTRYPOINT ["/odata-recorder"]
CMD ["start"]

# --- integration: das Test-Binary (go test -c über tests/e2e) und das Hilfsprogramm uebergang über dem
# Binary der Stufe build (SPEC-037 Nr. 1). Der Treiber tools/harness/test-integration.sh führt je Stufe
# einen Container ohne Netz aus diesem Image; jeder RUN läuft ohne Netz.
FROM source AS integration
COPY --from=build /out/odata-recorder /out/odata-recorder
RUN --network=none go test -c -trimpath -o /out/e2e.test ./tests/e2e \
 && go build -trimpath -buildvcs=false -o /out/uebergang ./tests/e2e/uebergang

# --- contract: die Test-Binaries von src/bootstrap/abnahme und tests/integration (go test -c, SPEC-042 Nr. 1). Der Treiber
# tools/harness/test-contract.sh führt je Binary einen Container ohne Netz aus diesem Image, im Arbeitsverzeichnis
# des Pakets; jeder RUN läuft ohne Netz.
FROM source AS contract
RUN --network=none go test -c -trimpath -o /out/abnahme.test ./src/bootstrap/abnahme \
 && go test -c -trimpath -o /out/integration.test ./tests/integration

# --- lasttest: das Programm tests/lasttest und das Binary der Stufe build (SPEC-216). Der Treiber
# tools/harness/lasttest.sh fährt /out/lasttest in einem Container ohne Netz aus diesem Image; jeder RUN läuft ohne Netz.
# Die Stufe gehört zu keinem Gate.
FROM source AS lasttest
COPY --from=build /out/odata-recorder /out/odata-recorder
RUN --network=none go build -trimpath -buildvcs=false -o /out/lasttest ./tests/lasttest

# --- security: die Test-Binaries von src/adapters/driving/admin und src/bootstrap (go test -c) über der Stufe integration,
# die das Binary und e2e.test trägt (SPEC-041 Nr. 1). Der Treiber tools/harness/test-security.sh führt je Binary einen
# Container ohne Netz aus diesem Image, im Arbeitsverzeichnis des Pakets; jeder RUN läuft ohne Netz.
FROM integration AS security
RUN --network=none go test -c -trimpath -o /out/admin.test ./src/adapters/driving/admin \
 && go test -c -trimpath -o /out/bootstrap.test ./src/bootstrap

# --- handbuch: das Benutzerhandbuch und seine Beispiel-Dateien gegen das gebaute Binary der Stufe
# build, gefahren von pruefung (SPEC-200); jeder RUN ohne Netz. Die Wurzel trägt docs/user, die
# Makefiles, das Dockerfile und harness/mk.
FROM build AS handbuch
WORKDIR /handbuch
COPY docs/user docs/user
COPY Makefile d-check.mk repo.mk Dockerfile ./
COPY harness/mk harness/mk
RUN --network=none pruefung handbuch /out/odata-recorder /handbuch

# --- race: go test -race mit cgo über den Quellstand der Stufe source, gefahren von pruefung
# (SPEC-122). RACE_IMAGE bringt den C-Compiler mit; die Stufe bricht ab, wenn seine Go-Version
# von der der Stufe deps abweicht. Die Umgebung ist die von deps und lint, jeder RUN läuft ohne
# Netz; cgo schaltet allein `pruefung race` für seinen Aufruf ein, die Stufen deps bis build
# bleiben bei CGO_ENABLED=0.
FROM --platform=$BUILDPLATFORM ${RACE_IMAGE} AS race
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=readonly
COPY --from=deps /usr/local/go/VERSION /deps-go-version
RUN --network=none r="$(head -n 1 /usr/local/go/VERSION)" && d="$(head -n 1 /deps-go-version)" \
 && { [ "$r" = "$d" ] || { echo "Go-Version von race ($r) weicht von deps ($d) ab"; exit 1; }; }
COPY --from=deps /go/pkg/mod /go/pkg/mod
COPY --from=source /src ./
COPY --from=pruefung /out/pruefung /usr/local/bin/pruefung
RUN --network=none pruefung race /src

# --- lint: golangci-lint nach .golangci.yml und die eigenen Prüfungen von tools/harness/lint.sh
# auf dem Quellstand und auf tools/gegenproben, tools/groessenmarke, tools/katalog, tools/pruefung und tools/zeichen;
# die Module kommen aus deps.
FROM ${LINT_IMAGE} AS lint
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=readonly
COPY --from=deps /go/pkg/mod /go/pkg/mod
COPY --from=source /src ./
COPY .golangci.yml ./
COPY tools/gegenproben tools/gegenproben
COPY tools/groessenmarke tools/groessenmarke
COPY tools/katalog tools/katalog
COPY tools/pruefung tools/pruefung
COPY tools/zeichen tools/zeichen
COPY tools/harness/lint.sh /usr/local/bin/lint.sh
RUN --network=none sh /usr/local/bin/lint.sh

# --- a-check-bin: das Binary von a-check, wird in die Stufe gegenproben kopiert.
FROM ${A_CHECK_IMAGE} AS a-check-bin

# --- d-check-bin: das Binary von d-check (statisch gelinkt), wird in die Stufe gegenproben kopiert.
FROM ${D_CHECK_IMAGE} AS d-check-bin

# --- gegenproben: das Programm aus tools/gegenproben prüft, dass a-check, lint.sh,
# migration-check.sh, pruefung, groessenmarke, zeichen und katalog samt Treibern, die Größengrenzen von docs-check (d-check) und die Treiber des Lasttests und des Neustarttests einen Verstoß rot melden (SPEC-102). Es wird geprüft (gofmt, vet, Test), gebaut und gegen die
# Eingaben gefahren, die Fälle zu `pruefung race`, zu `groessenmarke`, zu `zeichen`, zu `katalog`, zu `d-check`, zum Lasttest und zum Neustarttest gegen ein Wegwerfverzeichnis statt der Eingaben.
FROM ${LINT_IMAGE} AS gegenproben
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=readonly
COPY --from=a-check-bin /a-check /usr/local/bin/a-check
COPY --from=d-check-bin /d-check /usr/local/bin/d-check
COPY --from=pruefung /out/pruefung /usr/local/bin/pruefung
COPY --from=groessenmarke /usr/local/bin/groessenmarke /usr/local/bin/groessenmarke
COPY --from=zeichen /usr/local/bin/zeichen /usr/local/bin/zeichen
COPY --from=katalog-bin /usr/local/bin/katalog /usr/local/bin/katalog
WORKDIR /gp
COPY tools/gegenproben ./
RUN --network=none f="$(gofmt -l .)" && { [ -z "$f" ] || { echo "nicht gofmt-formatiert:"; echo "$f"; exit 1; }; } \
 && go vet ./... && go test ./... && go build -trimpath -o /usr/local/bin/gegenproben .
WORKDIR /src
COPY --from=deps /go/pkg/mod /go/pkg/mod
COPY go.mod go.sum* .a-check.yml .d-check.yml .golangci.yml ./
COPY src ./src
COPY tools/harness/lint.sh tools/harness/migration-check.sh tools/harness/groessenmarke.sh tools/harness/zeichen.sh tools/harness/lasttest.sh tools/harness/test-image.sh tools/harness/
RUN --network=none gegenproben
