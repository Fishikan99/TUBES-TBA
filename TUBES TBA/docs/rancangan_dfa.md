# Spesifikasi Lexical Analyzer (Arsitektur Multi-DFA)

Pada tahap analisis leksikal, setiap potongan *lexeme* yang dihasilkan oleh proses *Split* akan dievaluasi secara beruntun melewati tujuh mesin otomata hingga ditemukan kecocokan. Mesin DFA pertama yang berhenti pada *accepting state* akan langsung menetapkan jenis token bagi *lexeme* tersebut. Apabila ketujuh mesin tidak ada yang menerima, sistem menghentikan proses dan menampilkan keluaran `Syntax Error`[cite: 3, 4].

Seluruh logika transisi pada berkas `dfa.go` dibangun murni menggunakan matriks pemetaan (`map[state]map[karakter]state`) tanpa memanfaatkan pustaka `regexp`[cite: 2]. Jika terbaca karakter yang tidak terdaftar pada jalur *state* aktif, pembacaan otomatis dialihkan menuju *dead state* ($\emptyset$) yang berstatus *Reject* (tidak digambarkan dalam graf demi menjaga keterbacaan visual).

Keterangan simbol graf: node dengan **lingkaran tunggal** menandakan *state* transisi biasa, sedangkan **lingkaran ganda** merepresentasikan *state* penerima (*Accept*).

| Urutan Uji | Modul DFA | Kategori Token yang Dihasilkan |
| :---: | :--- | :--- |
| 1 | `dfaKeyword` | `KW_INT`, `KW_IF`, `KW_ELSE`, `KW_WHILE`, `KW_RETURN` |
| 2 | `dfaIdentifier` | `ID` |
| 3 | `dfaInteger` | `INT_LIT` |
| 4 | `dfaAssignOp` | `ASSIGN` |
| 5 | `dfaRelOp` | `REL_OP` |
| 6 | `dfaArithOp` | `ARITH_OP` |
| 7 | `dfaDelimiter` | `LPAREN`, `RPAREN`, `LBRACE`, `RBRACE`, `COMMA`, `SEMI` |

**Alasan Penentuan Prioritas:** Sebuah kata kunci seperti `int` sebenarnya memenuhi pola `dfaKeyword` maupun `dfaIdentifier`. Dengan menempatkan pengecekan *keyword* pada urutan teratas, sistem memastikan `int` diklasifikasikan sebagai `KW_INT` alih-alih nama variabel (`ID`). Prinsip serupa berlaku pada operator `=` dan `==`: tanda `=` tunggal langsung ditangkap oleh `dfaAssignOp` (urutan ke-4), sementara `==` akan ditolak pada tahap tersebut sehingga diteruskan dan dikenali sebagai `REL_OP` oleh `dfaRelOp` (urutan ke-5)[cite: 3].

---

## 1. dfaKeyword

Definisi formal: $M = (Q, \Sigma, \delta, q_0, F)$ dengan himpunan *state* $Q = \{q_0, \dots, q_{19}\}$, alfabet input $\Sigma = \{\text{huruf}\}$, dan himpunan *state* akhir $F = \{q_3, q_4, q_8, q_{13}, q_{19}\}$.

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#c084fc', 'edgeLabelBackground': '#1e1b4b', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    S(( )) --> q0((q0))
    q0 -->|i| q1((q1))
    q1 -->|n| q2((q2))
    q2 -->|t| q3(((q3 int)))
    q1 -->|f| q4(((q4 if)))
    q0 -->|e| q5((q5))
    q5 -->|l| q6((q6))
    q6 -->|s| q7((q7))
    q7 -->|e| q8(((q8 else)))
    q0 -->|w| q9((q9))
    q9 -->|h| q10((q10))
    q10 -->|i| q11((q11))
    q11 -->|l| q12((q12))
    q12 -->|e| q13(((q13 while)))
    q0 -->|r| q14((q14))
    q14 -->|e| q15((q15))
    q15 -->|t| q16((q16))
    q16 -->|u| q17((q17))
    q17 -->|r| q18((q18))
    q18 -->|n| q19(((q19 return)))

    classDef awal fill:none,stroke:none;
    classDef biasa fill:#4c1d95,stroke:#c084fc,stroke-width:2px,color:#f5f3ff;
    classDef akhir fill:#9a3412,stroke:#fb923c,stroke-width:3px,color:#fff7ed;

    class S awal;
    class q0,q1,q2,q5,q6,q7,q9,q10,q11,q12,q14,q15,q16,q17,q18 biasa;
    class q3,q4,q8,q13,q19 akhir;
```

| State | i | n | t | f | e | l | s | w | h | r | u | Hasil Token |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| →q0 | q1 | | | | q5 | | | q9 | | q14 | | — |
| q1 | | q2 | | q4 | | | | | | | | — |
| q2 | | | q3 | | | | | | | | | — |
| *q3 | | | | | | | | | | | | `KW_INT` |
| *q4 | | | | | | | | | | | | `KW_IF` |
| q5 | | | | | | q6 | | | | | | — |
| q6 | | | | | | | q7 | | | | | — |
| q7 | | | | | q8 | | | | | | | — |
| *q8 | | | | | | | | | | | | `KW_ELSE` |
| q9 | | | | | | | | | q10 | | | — |
| q10 | q11 | | | | | | | | | | | — |
| q11 | | | | | | q12 | | | | | | — |
| q12 | | | | | q13 | | | | | | | — |
| *q13 | | | | | | | | | | | | `KW_WHILE` |
| q14 | | | | | q15 | | | | | | | — |
| q15 | | | q16 | | | | | | | | | — |
| q16 | | | | | | | | | | | q17 | — |
| q17 | | | | | | | | | | q18 | | — |
| q18 | | q19 | | | | | | | | | | — |
| *q19 | | | | | | | | | | | | `KW_RETURN` |

Kolom kosong mengindikasikan perpindahan menuju *dead state*. Pencocokan *keyword* membedakan huruf kapital dan huruf kecil (*case-sensitive*), sehingga penulisan seperti `Int` atau `IF` tidak diterima oleh mesin ini dan akan diteruskan untuk diproses sebagai `ID`[cite: 2].

---

## 2. dfaIdentifier

Aturan leksikal: karakter pertama wajib berupa alfabet atau garis bawah (`_`), lalu dapat dilanjutkan dengan kombinasi huruf, angka, maupun garis bawah sebanyak nol kali atau lebih[cite: 3].

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#c084fc', 'edgeLabelBackground': '#1e1b4b', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    S(( )) --> q0((q0))
    q0 -->|"a-z, A-Z, _"| q1(((q1)))
    q1 -->|"a-z, A-Z, 0-9, _"| q1

    classDef awal fill:none,stroke:none;
    classDef biasa fill:#4c1d95,stroke:#c084fc,stroke-width:2px,color:#f5f3ff;
    classDef akhir fill:#9a3412,stroke:#fb923c,stroke-width:3px,color:#fff7ed;

    class S awal;
    class q0 biasa;
    class q1 akhir;
```

| State | Alfabet | `_` | Angka | Karakter Lain |
| :--- | :---: | :---: | :---: | :---: |
| →q0 | q1 | q1 | ∅ | ∅ |
| *q1 | q1 | q1 | q1 | ∅ |

Ilustrasi: `total` dan `_x1` dinyatakan valid, sedangkan `2total` langsung ditolak pada karakter awal karena dimulai dengan digit.

---

## 3. dfaInteger

Aturan leksikal: rangkaian satu atau lebih karakter numerik (`0`–`9`) tanpa tanda titik maupun huruf[cite: 3].

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#c084fc', 'edgeLabelBackground': '#1e1b4b', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    S(( )) --> q0((q0))
    q0 -->|"0-9"| q1(((q1)))
    q1 -->|"0-9"| q1

    classDef awal fill:none,stroke:none;
    classDef biasa fill:#4c1d95,stroke:#c084fc,stroke-width:2px,color:#f5f3ff;
    classDef akhir fill:#9a3412,stroke:#fb923c,stroke-width:3px,color:#fff7ed;

    class S awal;
    class q0 biasa;
    class q1 akhir;
```

| State | Angka (`0-9`) | Karakter Lain |
| :--- | :---: | :---: |
| →q0 | q1 | ∅ |
| *q1 | q1 | ∅ |

Ilustrasi: bilangan bulat seperti `0` dan `100` diterima, sedangkan bilangan desimal `3.14` ditolak karena tanda titik (`.`) mengarah ke *dead state*.

---

## 4. dfaAssignOp

Aturan leksikal: hanya mengenali satu karakter simbol sama dengan (`=`)[cite: 3].

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#c084fc', 'edgeLabelBackground': '#1e1b4b', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    S(( )) --> q0((q0))
    q0 -->|"="| q1(((q1)))

    classDef awal fill:none,stroke:none;
    classDef biasa fill:#4c1d95,stroke:#c084fc,stroke-width:2px,color:#f5f3ff;
    classDef akhir fill:#9a3412,stroke:#fb923c,stroke-width:3px,color:#fff7ed;

    class S awal;
    class q0 biasa;
    class q1 akhir;
```

| State | `=` | Karakter Lain |
| :--- | :---: | :---: |
| →q0 | q1 | ∅ |
| *q1 | ∅ | ∅ |

Apabila masukan berupa `==`, pembacaan karakter kedua dari `q1` tidak memiliki jalur keluar sehingga otomata menolaknya.

---

## 5. dfaRelOp

Aturan leksikal: memvalidasi operator relasional `==`, `!=`, `<`, `>`, `<=`, serta `>=`. Karena `q1` dan `q3` merupakan *non-accepting state*, kemunculan `=` maupun `!` yang berdiri sendiri tidak akan lolos di mesin ini[cite: 3].

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#c084fc', 'edgeLabelBackground': '#1e1b4b', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    S(( )) --> q0((q0))
    q0 -->|"="| q1((q1))
    q1 -->|"="| q2(((q2)))
    q0 -->|"!"| q3((q3))
    q3 -->|"="| q4(((q4)))
    q0 -->|"#60;"| q5(((q5)))
    q5 -->|"="| q6(((q6)))
    q0 -->|"#62;"| q7(((q7)))
    q7 -->|"="| q8(((q8)))

    classDef awal fill:none,stroke:none;
    classDef biasa fill:#4c1d95,stroke:#c084fc,stroke-width:2px,color:#f5f3ff;
    classDef akhir fill:#9a3412,stroke:#fb923c,stroke-width:3px,color:#fff7ed;

    class S awal;
    class q0,q1,q3 biasa;
    class q2,q4,q5,q6,q7,q8 akhir;
```

| State | `=` | `!` | `<` | `>` | Pola Valid |
| :--- | :---: | :---: | :---: | :---: | :--- |
| →q0 | q1 | q3 | q5 | q7 | — |
| q1 | q2 | ∅ | ∅ | ∅ | — |
| *q2 | ∅ | ∅ | ∅ | ∅ | `==` |
| q3 | q4 | ∅ | ∅ | ∅ | — |
| *q4 | ∅ | ∅ | ∅ | ∅ | `!=` |
| *q5 | q6 | ∅ | ∅ | ∅ | `<` |
| *q6 | ∅ | ∅ | ∅ | ∅ | `<=` |
| *q7 | q8 | ∅ | ∅ | ∅ | `>` |
| *q8 | ∅ | ∅ | ∅ | ∅ | `>=` |

---

## 6. dfaArithOp

Aturan leksikal: memvalidasi satu karakter operator matematika dasar (`+`, `-`, `*`, atau `/`)[cite: 3].

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#c084fc', 'edgeLabelBackground': '#1e1b4b', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    S(( )) --> q0((q0))
    q0 -->|"+, -, *, /"| q1(((q1)))

    classDef awal fill:none,stroke:none;
    classDef biasa fill:#4c1d95,stroke:#c084fc,stroke-width:2px,color:#f5f3ff;
    classDef akhir fill:#9a3412,stroke:#fb923c,stroke-width:3px,color:#fff7ed;

    class S awal;
    class q0 biasa;
    class q1 akhir;
```

| State | `+`, `-`, `*`, `/` | Karakter Lain |
| :--- | :---: | :---: |
| →q0 | q1 | ∅ |
| *q1 | ∅ | ∅ |

---

## 7. dfaDelimiter

Aturan leksikal: mengenali enam tanda baca pembatas, di mana setiap *accepting state* memetakan token terminal yang spesifik[cite: 3].

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#c084fc', 'edgeLabelBackground': '#1e1b4b', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    S(( )) --> q0((q0))
    q0 -->|"("| q1(((q1 LPAREN)))
    q0 -->|")"| q2(((q2 RPAREN)))
    q0 -->|"#123;"| q3(((q3 LBRACE)))
    q0 -->|"#125;"| q4(((q4 RBRACE)))
    q0 -->|","| q5(((q5 COMMA)))
    q0 -->|"#59;"| q6(((q6 SEMI)))

    classDef awal fill:none,stroke:none;
    classDef biasa fill:#4c1d95,stroke:#c084fc,stroke-width:2px,color:#f5f3ff;
    classDef akhir fill:#9a3412,stroke:#fb923c,stroke-width:3px,color:#fff7ed;

    class S awal;
    class q0 biasa;
    class q1,q2,q3,q4,q5,q6 akhir;
```

| State | `(` | `)` | `{` | `}` | `,` | `;` | Token Terbentuk |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| →q0 | q1 | q2 | q3 | q4 | q5 | q6 | — |
| *q1 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `LPAREN` |
| *q2 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `RPAREN` |
| *q3 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `LBRACE` |
| *q4 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `RBRACE` |
| *q5 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `COMMA` |
| *q6 | ∅ | ∅ | ∅ | ∅ | ∅ | ∅ | `SEMI` |

---

## Simulasi Pengujian Lexeme Tidak Valid

Pengujian pada *lexeme* `2total`[cite: 4]:

| Modul Uji | Alur Perpindahan State | Status |
| :--- | :--- | :---: |
| `dfaKeyword` | `q0` $\xrightarrow{2}$ $\emptyset$ | Reject |
| `dfaIdentifier` | `q0` $\xrightarrow{2}$ $\emptyset$ | Reject |
| `dfaInteger` | `q0` $\xrightarrow{2}$ `q1` $\xrightarrow{\text{t}}$ $\emptyset$ | Reject |
| `dfaAssignOp`, `dfaRelOp`, `dfaArithOp`, `dfaDelimiter` | `q0` $\xrightarrow{2}$ $\emptyset$ | Reject |

Karena tidak ada satu pun DFA yang berakhir di *accepting state*, eksekusi langsung dihentikan dan program mengeluarkan `Syntax Error` tanpa melanjutkan ke tahapan *parsing* CYK[cite: 3, 4].
