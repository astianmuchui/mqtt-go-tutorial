#!/bin/bash

set -e

DAYS_VALID=365
CA_SUBJ="/C=US/ST=State/L=City/O=MyOrg/OU=IoT/CN=MyMQTTCA"
SERVER_SUBJ="/C=US/ST=State/L=City/O=MyOrg/OU=IoT/CN=localhost"
CLIENT_SUBJ="/C=US/ST=State/L=City/O=MyOrg/OU=IoT/CN=mqtt-client"
OUT_DIR="certs"

mkdir -p "$OUT_DIR"
cd "$OUT_DIR"

openssl genrsa -out ca.key 2048
openssl req -x509 -new -nodes -key ca.key -sha256 -days $DAYS_VALID -out ca.crt -subj "$CA_SUBJ"

openssl genrsa -out server.key 2048
openssl req -new -key server.key -out server.csr -subj "$SERVER_SUBJ"
openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt -days $DAYS_VALID -sha256

openssl genrsa -out client.key 2048
openssl req -new -key client.key -out client.csr -subj "$CLIENT_SUBJ"
openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt -days $DAYS_VALID -sha256
ls -l