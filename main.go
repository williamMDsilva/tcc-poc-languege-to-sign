package main

import (
	"crypto"
	"crypto/x509"
	"log"
	"os"
	"time"

	"github.com/digitorus/pdfsign/sign"
	"software.sslmate.com/src/go-pkcs12"
)

func main() {
	start := time.Now()

	pfxPath := "certificado.pfx"
	pfxPass := "william"
	inputPdf := "input.pdf"
	outputPdf := "signed.pdf"

	pfxData, err := os.ReadFile(pfxPath)
	if err != nil {
		log.Fatal(err)
	}

	privKey, cert, caCerts, err := pkcs12.DecodeChain(pfxData, pfxPass)
	if err != nil {
		log.Fatal(err)
	}

	signer, ok := privKey.(crypto.Signer)
	if !ok {
		log.Fatal("chave privada não implementa crypto.Signer")
	}

	var chain []*x509.Certificate
	chain = append(chain, cert)
	chain = append(chain, caCerts...)

	signData := sign.SignData{
		Signer:            signer,
		Certificate:       cert,
		CertificateChains: [][]*x509.Certificate{chain},
		Signature: sign.SignDataSignature{
			CertType: sign.ApprovalSignature,
			Info: sign.SignDataSignatureInfo{
				Name:        "William",
				Location:    "Brasil",
				Reason:      "Assinatura do william no documento",
				ContactInfo: "william.moreirasilva@hotmail.com",
			},
		},
	}

	err = sign.SignFile(inputPdf, outputPdf, signData)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("PDF assinado com sucesso! (%.3f s)", time.Since(start).Seconds())
}
