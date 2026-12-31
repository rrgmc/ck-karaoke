# The French encryption declaration

France asks for a declaration before an app that contains encryption is offered
there. Apple asks for its result, the attestation, before CK Karaoke can be
offered in the French App Store. These are the drafts for that declaration.

| File | Use |
|---|---|
| `form-answers.md` | What to enter in the form, in French, with a translation |
| `commercial-brochure.pdf` | Required attachment |
| `technical-brochure.pdf` | Required attachment |
| `translation.md` | The technical brochure in English |

`build.sh` makes the PDFs from the `.html` files.

## Steps

1. Read `translation.md` and `form-answers.md`. The person who files signs that
   everything is correct.
2. Open the [form](https://demarche.numerique.gouv.fr/commencer/declaration-relative-a-un-moyen-de-cryptologie)
   and create an account. The [guide](https://cyber.gouv.fr/documents/823/260331_Notice_V3.pdf)
   explains each field, in French.
3. Fill in the form and attach the two brochures.
4. Download the statement ("attestation") from the third part of the form, sign
   it, and attach it too.
5. Send the form. An email confirms that it arrived, and a second one links to
   the attestation. The decree of 2007 gives the agency one month.
6. Upload the attestation in App Store Connect, under the app's encryption
   documents, and add France to the countries.

Personal details, such as an address, belong in the form and not in this
repository.

## Keep it true

The documents describe version 1.11.0 and later. Update them when the app starts
to use other encryption, or connects to anything besides the karaoke unit.
