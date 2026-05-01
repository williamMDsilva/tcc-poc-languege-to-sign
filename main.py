from pyhanko.sign import signers, fields
from pyhanko.sign.fields import SigFieldSpec
from pyhanko.pdf_utils.incremental_writer import IncrementalPdfFileWriter
import time

pfx_path   = "certificado.pfx"
pfx_pass   = b"william"
input_pdf  = "input.pdf"
output_pdf = "signed.pdf"

start = time.perf_counter()

signer = signers.SimpleSigner.load_pkcs12(pfx_path, passphrase=pfx_pass)

with open(input_pdf, "rb") as inf, open(output_pdf, "wb") as outf:
    writer = IncrementalPdfFileWriter(inf)

    fields.append_signature_field(writer, SigFieldSpec(sig_field_name="Signature1"))

    signers.sign_pdf(
        writer,
        signers.PdfSignatureMetadata(
            field_name="Signature1",
            reason="Assinatura do william no documento",
            location="Brasil",
            contact_info="william.moreirasilva@hotmail.com",
        ),
        signer=signer,
        output=outf,
    )

print(f"PDF assinado com sucesso! ({time.perf_counter() - start:.3f} s)")
