# The technical brochure in English

App for iPhone and iPad, from version 1.11.0.

## 1. Summary

- The app uses one encryption algorithm: DES, to read the message with which a
  karaoke machine announces itself on the local network.
- It also contains the standard TLS library of the Go language. It does not use it.
- It encrypts no data of the user and offers no encryption function.

## 2. How it works and communicates

The app is written in Go and Swift. It communicates in two ways.

| Communication | Protocol | Encryption |
|---|---|---|
| With the karaoke machine, on the local network | RakNet over UDP: finding the machine, commands, copying the song list | None, except the machine's announcement (section 3) |
| Between the screen and the app's internal server, on the same phone | HTTP on the loopback address 127.0.0.1 | None |

Links to a web page, such as the privacy policy, open outside the app, in the
browser or another app.

The program also contains the network client of another app by the same publisher,
CK Queue Remote, which is built from the same source code. CK Karaoke does not use
it.

## 3. Algorithm used: DES

| | |
|---|---|
| Algorithm and mode | DES, CBC, no padding |
| Key size | 56 effective bits (64 with parity) |
| Key and initialization vector | Fixed, the same in every installation, written in the public source code. The user cannot see or change them in the app. |
| Data | The machine's announcement: product family, model and the id of its song list |
| Direction | Reading only: the app recovers the plain text. It creates and sends no encrypted message. The machine encodes its message with DES's inverse operation, so the app reads it with the encryption operation. |
| Purpose | Compatibility with the format that the machine imposes |
| Implementation | Package `crypto/des` of Go's standard library |

## 4. Algorithms present but not used

Go's package `net/http`, which serves the app's screens, always includes the TLS
library `crypto/tls` (TLS 1.2 and 1.3, and earlier versions). The app opens and
accepts no TLS connection. An included DNS library also contains signature
functions, which are not used either.

| Function | Algorithms present | Sizes |
|---|---|---|
| Symmetric encryption | AES (GCM, CBC), ChaCha20-Poly1305, 3DES (CBC), RC4 | AES: 128 and 256 bits; ChaCha20: 256 bits; 3DES: 168 bits; RC4: 128 bits |
| Key exchange | ECDH (X25519, P-256, P-384, P-521), ML-KEM, RSA | ECDH: 256 to 521 bits; ML-KEM: 768 and 1024 |
| Signature | RSA, ECDSA, Ed25519, ML-DSA | ECDSA: 256 to 521 bits; RSA: depends on the key |
| Hashing and integrity | MD5, SHA-1, SHA-2, SHA-3, HMAC, HKDF | 128 to 512 bits |

## 5. Other functions

- SHA-256 recognizes the version of the interface's internal files. No key is used.
- Random numbers come from iOS. They serve as identifiers, not as encryption keys.

## 6. What the user can reach

The app gives access to no encryption setting, no key, and no function to encrypt
or decrypt a file, a message or a communication. The user installs it alone from
the App Store.

## 7. Source code

The source code is public: https://github.com/rrgmc/ck-karaoke. The use of DES is in
`protocol/discovery.go`, and `docs/PROTOCOL.md` describes the message.

Publisher: Rangel Reale
