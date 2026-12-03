#!/usr/bin/env bash

frames=(⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏)
verde=$'\e[32m'
rojo=$'\e[31m'
reset=$'\e[0m'

trap 'tput cnorm' EXIT

paso() {
    local msg=$1; shift
    local log
    log=$(mktemp)

    "$@" >"$log" 2>&1 &
    local pid=$!

    local i=0
    tput civis
    while kill -0 "$pid" 2>/dev/null; do
        printf "\r%s%s%s %s" "$verde" "${frames[i]}" "$reset" "$msg"
        i=$(( (i + 1) % ${#frames[@]} ))
        sleep 0.08
    done

    wait "$pid"
    local estado=$?
    tput cnorm
    printf "\r\e[K"

    if [[ $estado -eq 0 ]]; then
        echo -e "${verde}[ OK ]${reset} $msg"
        rm -f "$log"
    else
        echo -e "${rojo}[ ERROR ]${reset} $msg (código $estado)"
        cat "$log"
        rm -f "$log"
        exit "$estado"
    fi
}

echo "building cnc"
cd cnc || exit 1

db_create(){
    mariadb -u root -p < db.sql
}
cnc_install() {
    go mod init cnc
    go get golang.org/x/crypto/ssh
    go get golang.org/x/term
    go mod tidy
}

keyssh_generate(){
    ssh-keygen -t ed25519 -f host_key -N ""
}
paso "Creando base de datos" db_create
paso "Instalando dependencias" cnc_install
paso "Generando key-ssh" keyssh_generate
paso "Compilando cnc" go build -o cnc *.go


echo "building server"
cd servers || exit 1

server_install() {
    go mod init server
    go get github.com/fclairamb/ftpserverlib
    go get github.com/spf13/afero
    go get github.com/pin/tftp/v3
    go mod tidy
}

paso "Instalando dependencias" server_install
paso "Compilando servidor"     go build -o server server.go

# rm server.go