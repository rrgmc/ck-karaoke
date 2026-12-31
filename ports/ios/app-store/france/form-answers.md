# Answers for the form

The headings follow the agency's guide of March 31, 2026. The real form may word
or order them differently.

## First page

Choose **Pour vous** (for yourself).

## 1. Bénéficiaire (who declares)

- **Personne morale ou particulier:** Particulier (a private person). Choose
  Personne morale only if a company publishes the app.
- Name, address, email and phone: yours. Use the same name as in App Store
  Connect.

## 2.1 Informations générales (the product)

| Field | Answer |
|---|---|
| Marque de distribution (brand) | CK Karaoke |
| Dénomination (name, shown on the attestation) | CK Karaoke |
| Version | The version that goes to the App Store |
| Référence commerciale (reference) | com.rrgmc.ckkaraoke |
| Date de mise sur le marché (release date) | The planned date in France, at least one month after filing |
| Fabricant (maker) | You are the maker, so leave the fields for another maker empty |

If the form asks for the operations, the ones that fit are **fourniture**
(supply) and **importation**.

## 2.2 Description fonctionnelle (what it does)

**Matériel ou logiciel:** Logiciel (software).

**Description générale:**

> CK Karaoke est une application gratuite pour iPhone et iPad. Elle sert de
> télécommande à un appareil de karaoké relié au même réseau local : recherche de
> chansons, file d’attente, commande de la lecture et favoris. Elle n’a pas pour
> but de protéger des informations.

*CK Karaoke is a free app for iPhone and iPad. It serves as a remote control for a
karaoke machine on the same local network: song search, queue, playback control
and favorites. Its purpose is not to protect information.*

**Fonction principale:** Entrer une autre option (enter another option):

> Télécommande d’un appareil de karaoké sur le réseau local

*Remote control of a karaoke machine on the local network*

## 2.3 Description technique (the encryption)

**Cryptographie intégrée et utilisation:**

> L’application utilise DES uniquement pour lire le message par lequel l’appareil
> de karaoké s’annonce sur le réseau local (famille de produit, modèle,
> identifiant de la liste de chansons). La clé est fixe et publique.
> L’application ne chiffre aucune donnée de l’utilisateur et n’envoie aucun
> message chiffré. Elle contient aussi la bibliothèque TLS standard du langage
> Go, incluse automatiquement, mais elle n’ouvre et n’accepte aucune connexion
> TLS.

*The app uses DES only to read the message with which the karaoke machine
announces itself on the local network (product family, model, song list id). The
key is fixed and public. The app encrypts no data of the user and sends no
encrypted message. It also contains the standard TLS library of the Go language,
included automatically, but it opens and accepts no TLS connection.*

**Catégories:** Confidentialité (confidentiality).

**Protocoles sécurisés utilisés:**

> Aucun. La bibliothèque TLS est présente mais non utilisée.

*None. The TLS library is present but not used.*

## 2.4 Algorithmes (one entry each)

| Algorithme | Mode | Clé (bits) | Utilisation |
|---|---|---|---|
| DES | CBC | 56 | Lecture du message d’annonce de l’appareil |
| AES | GCM, CBC | 128, 256 | Présent dans la bibliothèque TLS, non utilisé |
| ChaCha20-Poly1305 | AEAD | 256 | Présent dans la bibliothèque TLS, non utilisé |
| 3DES | CBC | 168 | Présent dans la bibliothèque TLS, non utilisé |
| RC4 | Flux | 128 | Présent dans la bibliothèque TLS, non utilisé |
| ECDH | X25519, P-256, P-384, P-521 | 256 à 521 | Présent dans la bibliothèque TLS, non utilisé |
| ML-KEM | 768, 1024 | Sans objet | Présent dans la bibliothèque TLS, non utilisé |
| RSA, ECDSA, Ed25519, ML-DSA | Signature | Variable | Présents dans les bibliothèques TLS et DNS, non utilisés |

*DES reads the announcement of the machine. All others are present in a library and
not used.*

## 3. Pièces à joindre (attachments)

- **Brochure commerciale:** `commercial-brochure.pdf`
- **Brochure technique:** `technical-brochure.pdf`
- **Attestation:** the form's own template, filled in and signed

A company also needs a registration document not older than three months, and a
document that presents it.

## Questions for the agency

The guide does not answer these. Ask them on the site, with the file:

> Bonjour,
>
> 1. Une nouvelle version de l’application, avec la même cryptographie,
>    nécessite-t-elle une nouvelle déclaration ?
> 2. L’application utilise seulement DES (56 bits) pour lire le message d’annonce
>    d’un appareil. La bibliothèque TLS est présente, mais jamais utilisée. Une
>    déclaration est-elle bien nécessaire dans ce cas ?
> 3. La déclaration est-elle gratuite, et un particulier qui réside hors de
>    France peut-il la faire lui-même ?
>
> Merci d’avance.

*1. Does a new version of the app with the same encryption need a new declaration?
2. The app uses only DES (56 bits), to read a machine's announcement. The TLS
library is present but never used. Is a declaration really needed in this case?
3. Is the declaration free, and can a private person who lives outside France file
it?*
