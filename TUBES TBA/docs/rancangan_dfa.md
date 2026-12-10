# Rancangan DFA (Lexical Analyzer)

Setiap *lexeme* hasil pemecahan fungsi `Split` diuji secara berurutan ke **7 mesin DFA** berikut. Mesin DFA pertama yang berhenti pada *accepting state* (lingkaran ganda) akan menentukan token terminalnya. Jika ketujuh DFA menolak *lexeme* tersebut, program langsung berhenti dan mencetak `Syntax Error`.

Seluruh mesin DFA diimplementasikan pada `dfa.go` dalam bentuk **state transition table** (`map[state]map[byte]state`) tanpa menggunakan package `regexp`. Karakter yang tidak memiliki transisi keluar dari state aktif otomatis diarahkan menuju *dead state* (`∅`), yaitu **Reject**.

Notasi diagram: node berbentuk **lingkaran ganda** merepresentasikan state akhir (*Accept*).

| Prioritas | Fungsi DFA | Token Terminal |
| :---: | :--- | :--- |
| 1 | `dfaInteger` | `INT_LIT` |
| 2 | `dfaDelimiter` | `LPAREN`, `RPAREN`, `LBRACE`, `RBRACE`, `COMMA`, `SEMI` |
| 3 | `dfaArithOp` | `ARITH_OP` |
| 4 | `dfaAssignOp` | `ASSIGN` |
| 5 | `dfaRelOp` | `REL_OP` |
| 6 | `dfaKeyword` | `KW_INT`, `KW_IF`, `KW_ELSE`, `KW_WHILE`, `KW_RETURN` |
| 7 | `dfaIdentifier` | `ID` |

**Mengapa urutan prioritas penting:**
* Kata kunci seperti `while` atau `return` diterima oleh `dfaKeyword` sekaligus `dfaIdentifier`. Karena `dfaKeyword` berada pada prioritas 6 (sebelum `dfaIdentifier` di prioritas 7), kata kunci dipetakan menjadi `KW_WHILE` / `KW_RETURN`, bukan `ID`.
* Operator `=` diterima oleh `dfaAssignOp` (prioritas 4), sedangkan `==` ditolak oleh `dfaAssignOp` pada karakter kedua lalu diterima oleh `dfaRelOp` (prioritas 5).

---

## 1. dfaInteger

M = (Q, Σ, δ, S0, F), dengan Q = {S0, S1}, Σ = {0–9}, F = {S1}.

```mermaid
flowchart LR
    Start([start]) --> S0
    S0 -->|"0-9"| S1(((S1)))
    S1 -->|"0-9"| S1
```

| State | `0-9` | lainnya | Token jika berhenti di sini |
| :--- | :---: | :---: | :--- |
| →S0 | S1 | ∅ | – |
| *S1 | S1 | ∅ | `INT_LIT` |

Contoh: `0` dan `2048` diterima. `3.14` ditolak karena karakter `.` tidak memiliki transisi dari `S1`.

---

## 2. dfaDelimiter

M = (Q, Σ, δ, S0, F), dengan Q = {S0, S1, S2, S3, S4, S5, S6}, F = {S1, S2, S3, S4, S5, S6}.

```mermaid
flowchart LR
    Start([start]) --> S0
    S0 -->|"("| S1(((S1 LPAREN)))
    S0 -->|")"| S2(((S2 RPAREN)))
    S0 -->|"#123;"| S3(((S3 LBRACE)))
    S0 -->|"#125;"| S4(((S4 RBRACE)))
    S0 -->|","| S5(((S5 COMMA)))
    S0 -->|"#59;"| S6(((S6 SEMI)))
```

| State | `(` | `)` | `{` | `}` | `,` | `;` | Token jika berhenti di sini |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| →S0 | S1 | S2 | S3 | S4 | S5 | S6 | – |
| *S1 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `LPAREN` |
| *S2 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `RPAREN` |
| *S3 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `LBRACE` |
| *S4 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `RBRACE` |
| *S5 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `COMMA` |
| *S6 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `SEMI` |

---

## 3. dfaArithOp

M = (Q, Σ, δ, S0, F), dengan Q = {S0, S1}, Σ = {+, -, *, /}, F = {S1}.

```mermaid
flowchart LR
    Start([start]) --> S0
    S0 -->|"+, -, *, /"| S1(((S1)))
```

| State | `+` | `-` | `*` | `/` | lainnya | Token jika berhenti di sini |
| :--- | :---: | :---: | :---: | :---: | :---: | :--- |
| →S0 | S1 | S1 | S1 | S1 | ∅ | – |
| *S1 | ∅ | ∅ | ∅ | ∅ | ∅ | `ARITH_OP` |

---

## 4. dfaAssignOp

M = (Q, Σ, δ, S0, F), dengan Q = {S0, S1}, Σ = {=}, F = {S1}.

```mermaid
flowchart LR
    Start([start]) --> S0
    S0 -->|"="| S1(((S1)))
```

| State | `=` | lainnya | Token jika berhenti di sini |
| :--- | :---: | :---: | :--- |
| →S0 | S1 | ∅ | – |
| *S1 | ∅ | ∅ | `ASSIGN` |

Lexeme `==` ditolak karena `S1` tidak memiliki transisi keluar untuk karakter `=`.

---

## 5. dfaRelOp

M = (Q, Σ, δ, S0, F), dengan Q = {S0, S1, S2, S3, S4}, Σ = {<, >, =, !}, F = {S1, S4}. State `S2` (`=`) dan `S3` (`!`) **bukan** state akhir, sehingga `=` tunggal dan `!` tunggal ditolak.

```mermaid
flowchart LR
    Start([start]) --> S0
    S0 -->|"#60;, #62;"| S1(((S1)))
    S1 -->|"="| S4(((S4)))
    S0 -->|"="| S2
    S2 -->|"="| S4
    S0 -->|"!"| S3
    S3 -->|"="| S4
```

| State | `<` | `>` | `=` | `!` | Lexeme yang diterima | Token jika berhenti di sini |
| :--- | :---: | :---: | :---: | :---: | :--- | :--- |
| →S0 | S1 | S1 | S2 | S3 | – | – |
| *S1 | ∅ | ∅ | S4 | ∅ | `<`, `>` | `REL_OP` |
| S2 | ∅ | ∅ | S4 | ∅ | – | – |
| S3 | ∅ | ∅ | S4 | ∅ | – | – |
| *S4 | ∅ | ∅ | ∅ | ∅ | `<=`, `>=`, `==`, `!=` | `REL_OP` |

---

## 6. dfaKeyword

M = (Q, Σ, δ, S0, F), dengan Q = {S0, …, S19}, Σ = huruf, F = {S3, S4, S8, S13, S19}.

```mermaid
flowchart LR
    Start([start]) --> S0
    S0 -->|i| S1
    S1 -->|n| S2
    S2 -->|t| S3(((S3 int)))
    S1 -->|f| S4(((S4 if)))
    S0 -->|e| S5
    S5 -->|l| S6
    S6 -->|s| S7
    S7 -->|e| S8(((S8 else)))
    S0 -->|w| S9
    S9 -->|h| S10
    S10 -->|i| S11
    S11 -->|l| S12
    S12 -->|e| S13(((S13 while)))
    S0 -->|r| S14
    S14 -->|e| S15
    S15 -->|t| S16
    S16 -->|u| S17
    S17 -->|r| S18
    S18 -->|n| S19(((S19 return)))
```

| State | i | n | t | f | e | l | s | w | h | r | u | Token jika berhenti di sini |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| →S0 | S1 | | | | S5 | | | S9 | | S14 | | – |
| S1 | | S2 | | S4 | | | | | | | | – |
| S2 | | | S3 | | | | | | | | | – |
| *S3 | | | | | | | | | | | | `KW_INT` |
| *S4 | | | | | | | | | | | | `KW_IF` |
| S5 | | | | | | S6 | | | | | | – |
| S6 | | | | | | | S7 | | | | | – |
| S7 | | | | | S8 | | | | | | | – |
| *S8 | | | | | | | | | | | | `KW_ELSE` |
| S9 | | | | | | | | | S10 | | | – |
| S10 | S11 | | | | | | | | | | | – |
| S11 | | | | | | S12 | | | | | | – |
| S12 | | | | | S13 | | | | | | | – |
| *S13 | | | | | | | | | | | | `KW_WHILE` |
| S14 | | | | | S15 | | | | | | | – |
| S15 | | | S16 | | | | | | | | | – |
| S16 | | | | | | | | | | | S17 | – |
| S17 | | | | | | | | | | S18 | | – |
| S18 | | S19 | | | | | | | | | | – |
| *S19 | | | | | | | | | | | | `KW_RETURN` |

Sel kosong berarti transisi menuju *dead state* (`∅`). Keyword bersifat *case-sensitive*, sehingga `While` atau `INT` ditolak DFA ini dan diteruskan ke `dfaIdentifier` untuk diterima sebagai `ID`.

---

## 7. dfaIdentifier

M = (Q, Σ, δ, S0, F), dengan Q = {S0, S1}, Σ = {a–z, A–Z, 0–9, _}, F = {S1}.

```mermaid
flowchart LR
    Start([start]) --> S0
    S0 -->|"a-z, A-Z, _"| S1(((S1)))
    S1 -->|"a-z, A-Z, 0-9, _"| S1
```

| State | huruf (`a-z, A-Z`) | `_` | digit (`0-9`) | lainnya | Token jika berhenti di sini |
| :--- | :---: | :---: | :---: | :---: | :--- |
| →S0 | S1 | S1 | ∅ | ∅ | – |
| *S1 | S1 | S1 | S1 | ∅ | `ID` |

Contoh: `counter` dan `_temp2` diterima. `9nilai` ditolak karena karakter pertama berupa digit.

---

## Contoh Penelusuran

### 1. Lexeme `9nilai` (Reject)

| DFA | Jejak Transisi | Hasil |
| :--- | :--- | :---: |
| `dfaInteger` | S0 --9--> S1 --n--> ∅ | Reject |
| `dfaDelimiter` .. `dfaKeyword` | S0 --9--> ∅ | Reject |
| `dfaIdentifier` | S0 --9--> ∅ | Reject |

Ketujuh DFA menolak `9nilai`, sehingga program langsung mencetak `Syntax Error` tanpa melanjutkan ke tahap CYK parser.

### 2. Lexeme `>=` (Accept)

| DFA | Jejak Transisi | Hasil |
| :--- | :--- | :---: |
| `dfaInteger` .. `dfaAssignOp` | S0 --`>`--> ∅ | Reject |
| `dfaRelOp` | S0 --`>`--> S1 --`=`--> S4 | **Accept (`REL_OP`)** |