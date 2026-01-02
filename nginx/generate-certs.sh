#!/bin/bash
# generate-certs.sh - Genera certificados TLS autofirmados para desarrollo
# NOTA: Solo usar en desarrollo, nunca en producción

# Colores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}🔐 Generating self-signed TLS certificates for development...${NC}"

# Directorio donde se guardarán los certificados
CERT_DIR="nginx/certs"

# Crear directorio si no existe
mkdir -p $CERT_DIR

# Verificar si ya existen certificados
if [ -f "$CERT_DIR/server.crt" ] && [ -f "$CERT_DIR/server.key" ]; then
    echo -e "${YELLOW}⚠️  Certificates already exist in $CERT_DIR${NC}"
    read -p "Do you want to regenerate them? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${GREEN}✅ Using existing certificates${NC}"
        exit 0
    fi
fi

# Generar clave privada RSA de 2048 bits
echo -e "${GREEN}📝 Generating private key...${NC}"
openssl genrsa -out $CERT_DIR/server.key 2048

# Generar certificado autofirmado
# -new: crear nuevo request
# -x509: generar certificado autofirmado
# -days 365: válido por 1 año
echo -e "${GREEN}📜 Generating self-signed certificate...${NC}"
openssl req -new -x509 -days 365 \
    -key $CERT_DIR/server.key \
    -out $CERT_DIR/server.crt \
    -subj "/C=US/ST=Development/L=Local/O=IrrigationAnalytics/CN=localhost" \
    -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"

# Verificar que se crearon los archivos
if [ -f "$CERT_DIR/server.crt" ] && [ -f "$CERT_DIR/server.key" ]; then
    echo -e "${GREEN}✅ Certificates generated successfully!${NC}"
    echo ""
    echo "Certificate details:"
    openssl x509 -in $CERT_DIR/server.crt -noout -subject -dates
    echo ""
    echo -e "${YELLOW}⚠️  WARNING: Self-signed certificates for DEVELOPMENT ONLY${NC}"
    echo ""
    echo "Files created:"
    echo "  - $CERT_DIR/server.crt (certificate)"
    echo "  - $CERT_DIR/server.key (private key)"
else
    echo -e "${RED}❌ Failed to generate certificates${NC}"
    exit 1
fi
