# pocsign

Assina digitalmente arquivos PDF usando um certificado PFX (PKCS#12), gerando uma assinatura compatível com Adobe Reader e demais leitores PDF.

## Gerando os certificados com OpenSSL

**1. Gerar a chave e o certificado da CA (autoridade certificadora própria):**

```bash
openssl req -x509 -newkey rsa:2048 -keyout ca.key -out ca.crt -days 365 -nodes \
  -subj "/C=BR/ST=Parana/L=Toledo/O=signer/OU=Signer/CN=Sgd/emailAddress=sgd@digitalsigner.com"
```

**2. Gerar a chave privada do usuário:**

```bash
openssl genrsa -out user.key 2048
```

**3. Gerar o CSR (Certificate Signing Request) do usuário:**

```bash
openssl req -new -key user.key -out user.csr \
  -subj "/C=BR/ST=Parana/L=Toledo/O=william/OU=William/CN=William/emailAddress=william.moreira@hotmail.com"
```

**4. Assinar o CSR com a CA, gerando o `user.crt`:**

```bash
openssl x509 -req -in user.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
  -out user.crt -days 365 -sha256
```

**5. Empacotar chave + certificado no `certificado.pfx`:**

```bash
openssl pkcs12 -export -out certificado.pfx -inkey user.key -in user.crt -certfile ca.crt -passout pass:william
```

---

## Pré-requisitos

- Java 11+
- Maven 3.6+
- Python 3.9+ (opcional)
- Go 1.22+ (opcional)

## Configuração

Coloque os seguintes arquivos na raiz do projeto:

| Arquivo | Descrição |
|---|---|
| `input.pdf` | PDF que será assinado |
| `certificado.pfx` | Certificado digital no formato PKCS#12 |

Abra `src/main/java/com/pocsign/Main.java` e ajuste as variáveis no topo do `main`:

```java
String pfxPath   = "certificado.pfx"; // caminho do certificado
String pfxPass   = "william";         // senha do certificado
String inputPdf  = "input.pdf";       // PDF de entrada
String outputPdf = "signed.pdf";      // PDF de saída
```

## Como rodar

**Java:**

```bash
mvn package
java -jar target/pocsign.jar
```

**Python:**

```bash
pip install pyhanko pyhanko-certvalidator
python3 main.py
```

**Go:**

```bash
go mod tidy
go run main.go
```

O arquivo `signed.pdf` será gerado na raiz do projeto.

---

## Comparativo entre linguagens

### Tempo de execução

Medido em ambiente local (macOS, Apple M1, PDF de 2 páginas):

| Linguagem | Tempo  |
|-----------|--------|
| Java      | 0.700s |
| Python    | 0.282s |
| Go        | 0.003s |

O Go é significativamente mais rápido por compilar para binário nativo e não ter overhead de VM ou interpretador. O Java inclui o tempo de inicialização da JVM e carregamento do BouncyCastle. O Python fica no meio-termo por ser interpretado mas com bibliotecas criptográficas em C por baixo.

> Os tempos acima refletem apenas a execução da assinatura, não o tempo de build/compilação.

---

### Tradeoffs por linguagem

**Java (iText 7)**
- Biblioteca mais madura e amplamente adotada para manipulação de PDF em produção
- API de alto nível com suporte nativo a PAdES, LTV, TSA e DocMDP
- Ecossistema robusto: fácil integração com Spring, Jakarta EE, microsserviços
- Maior tempo de execução devido ao startup da JVM
- Licença AGPL — uso comercial exige licença paga do iText
- Dependência do BouncyCastle precisa ser registrada manualmente como provider JVM

**Python (pyhanko)**
- Código mais conciso e legível
- Boa para scripts, automações e pipelines de processamento de documentos
- pyhanko suporta PAdES e validação de assinaturas, mas é menos adotada em produção corporativa
- Sem necessidade de compilação, fácil de iterar
- Performance limitada para volumes altos de documentos
- Gerenciamento de dependências pode ser frágil entre versões do pyhanko

**Go (digitorus/pdfsign)**
- Tempo de execução mais rápido — ideal para serviços de alta throughput
- Binário único sem dependências externas em runtime
- Biblioteca `digitorus/pdfsign` é menos madura que iText — API mais baixo nível
- Requer montagem manual da cadeia de certificados (`CertificateChains`)
- Sem suporte nativo a PAdES avançado, LTV ou TSA na lib utilizada

---

### Desafio: corrupção de arquivo no Go

Durante o desenvolvimento, a primeira implementação em Go com a lib `unidoc/unipdf` gerou PDFs corrompidos. A causa raiz foi a ausência da cadeia de certificados completa no campo `CertificateChains` do `SignData` — sem ela, a assinatura PKCS#7 ficava incompleta, e o Adobe Reader rejeitava ou não conseguia abrir o arquivo.

A solução foi passar explicitamente a cadeia montada com o certificado do usuário seguido dos certificados da CA:

```go
var chain []*x509.Certificate
chain = append(chain, cert)
chain = append(chain, caCerts...)

signData := sign.SignData{
    CertificateChains: [][]*x509.Certificate{chain},
    ...
}
```

Além disso, a lib `unidoc/unipdf` exige licença comercial e emite avisos em runtime sem uma chave de API registrada, o que também contribuiu para instabilidade nos testes. A migração para `digitorus/pdfsign` resolveu o problema.

---

### Maturidade do Java para assinatura de PDF

O Java é a escolha mais consolidada para assinatura digital de PDF em ambientes corporativos e governamentais pelos seguintes motivos:

- **iText** existe desde 2000 e é a referência de mercado para geração e manipulação de PDF em Java
- Suporte completo ao padrão **PDF Advanced Electronic Signatures (PAdES)** definido pelo ETSI
- Suporte a **LTV (Long Term Validation)** — embute dados de revogação (OCSP/CRL) no PDF para validação futura sem depender de serviços externos
- Suporte a **TSA (Timestamp Authority)** — carimbo de tempo criptográfico que prova quando o documento foi assinado
- Amplamente utilizado em sistemas de governo brasileiro (e-CAC, NF-e, SPED) e instituições financeiras
- Documentação extensa, comunidade ativa e suporte comercial disponível

---

## Resultado

A assinatura gerada é do tipo **PKCS#7 detached (CMS)**, o padrão reconhecido pelo Adobe Reader, Adobe Acrobat e demais validadores de assinatura digital PDF.
