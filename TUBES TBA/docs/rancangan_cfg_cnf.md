# Rancangan CFG dan Konversi CNF (Syntax Analyzer)

Setelah seluruh *lexeme* lolos tahap Multi-DFA dan terpetakan ke dalam barisan token terminal, **CYK Parser** memvalidasi struktur sintaksis program menggunakan aturan tata bahasa pada berkas eksternal `grammar_cnf.txt`. Jika simbol awal `PROGRAM` terbentuk pada sel puncak tabel CYK ($T[0][n-1]$), program mencetak `Accepted`; jika tidak, program mencetak `Syntax Error`.

---

## 1. Perancangan Context-Free Grammar (CFG)

Tata bahasa dirancang mengikuti seluruh batasan sintaksis Subset C++ bertipe tunggal `int` dengan 16 simbol terminal:
* **Simbol Awal ($S$):** `PROGRAM`
* **Simbol Terminal ($\Sigma$):** `KW_INT`, `KW_IF`, `KW_ELSE`, `KW_WHILE`, `KW_RETURN`, `ID`, `INT_LIT`, `ASSIGN`, `REL_OP`, `ARITH_OP`, `LPAREN`, `RPAREN`, `LBRACE`, `RBRACE`, `COMMA`, `SEMI`

### Aturan Produksi CFG Awal

```text
PROGRAM     -> FUNC_DEF | FUNC_DEF PROGRAM

FUNC_DEF    -> KW_INT ID LPAREN RPAREN BLOCK
             | KW_INT ID LPAREN PARAM_LIST RPAREN BLOCK

PARAM_LIST  -> PARAM | PARAM COMMA PARAM_LIST
PARAM       -> KW_INT ID

BLOCK       -> LBRACE STMT_LIST RBRACE
STMT_LIST   -> STMT | STMT STMT_LIST

STMT        -> DECL_STMT
             | ASSIGN_STMT
             | RETURN_STMT
             | IF_STMT
             | WHILE_STMT

DECL_STMT   -> KW_INT ID ASSIGN EXPR SEMI
ASSIGN_STMT -> ID ASSIGN EXPR SEMI
RETURN_STMT -> KW_RETURN EXPR SEMI

IF_STMT     -> KW_IF LPAREN COND RPAREN BLOCK
             | KW_IF LPAREN COND RPAREN BLOCK KW_ELSE BLOCK
WHILE_STMT  -> KW_WHILE LPAREN COND RPAREN BLOCK

COND        -> EXPR | EXPR REL_OP EXPR

EXPR        -> TERM | TERM ARITH_OP EXPR
TERM        -> ID | INT_LIT | LPAREN EXPR RPAREN
```

### Pertimbangan Desain CFG
* **Bebas Produksi $\varepsilon$ Sejak Awal:** Definisi fungsi tanpa parameter dipisahkan langsung menjadi `KW_INT ID LPAREN RPAREN BLOCK`, sementara setiap blok `{ ... }` mewajibkan minimal satu *statement* (`STMT_LIST`). Dengan demikian, tidak ada simbol *nullable* yang perlu dieliminasi.
* **Rekursi Kanan pada Daftar & Ekspresi:** Aturan `PROGRAM`, `PARAM_LIST`, `STMT_LIST`, dan `EXPR` menggunakan rekursi kanan untuk membentuk rantai fungsi, parameter, pernyataan, maupun operasi aritmetika beruntun seperti `total + (n * 2)`.

---

## 2. Tahapan Konversi Manual CFG ke CNF

Agar dapat diproses oleh algoritma CYK, setiap aturan produksi harus memenuhi tepat salah satu dari dua bentuk baku Chomsky Normal Form (CNF): `LHS -> RHS1 RHS2` (dua non-terminal) atau `LHS -> TERMINAL` (satu terminal).

### Langkah 1: Eliminasi Produksi $\varepsilon$
Tidak diperlukan perubahan karena seluruh aturan pada CFG awal sudah tidak memiliki transisi kosong ($\varepsilon$).

### Langkah 2: Eliminasi Produksi Unit (*Unit Productions* $A \rightarrow B$)
Aturan yang ruas kanannya hanya berisi satu simbol non-terminal (`PROGRAM -> FUNC_DEF`, `PARAM_LIST -> PARAM`, `STMT_LIST -> STMT`, `STMT -> ...`, `COND -> EXPR`, dan `EXPR -> TERM`) digantikan langsung dengan seluruh ruas kanan milik non-terminal tujuan. *(Catatan: aturan seperti `TERM -> ID` dan `TERM -> INT_LIT` bukan produksi unit karena `ID` dan `INT_LIT` adalah terminal).*

### Langkah 3: Isolasi Simbol Terminal pada Aturan $\ge 2$ Simbol
Setiap terminal yang muncul berdampingan dengan simbol lain dipisahkan ke dalam variabel non-terminal pembantu:

```text
T_INT    -> KW_INT        T_IF     -> KW_IF         T_ELSE   -> KW_ELSE
T_WHILE  -> KW_WHILE      T_RETURN -> KW_RETURN     T_ID     -> ID
T_ASSIGN -> ASSIGN        T_REL    -> REL_OP        T_ARITH  -> ARITH_OP
T_LP     -> LPAREN        T_RP     -> RPAREN        T_LB     -> LBRACE
T_RB     -> RBRACE        T_COMMA  -> COMMA         T_SEMI   -> SEMI
```

### Langkah 4: Dekomposisi Ruas Kanan $> 2$ Non-Terminal menjadi Biner
Aturan yang memiliki tiga non-terminal atau lebih dipecah secara berantai menggunakan variabel antara hingga seluruhnya berbentuk biner (`A -> B C`):

* **Header Fungsi & Parameter:**
  * `T_INT T_ID T_LP T_RP` $\rightarrow$ `FUNC_SIG -> T_INT T_ID`, `EMPTY_ARGS -> T_LP T_RP`, `FUNC_HDR_EMPTY -> FUNC_SIG EMPTY_ARGS`
  * `T_INT T_ID T_LP PARAM_LIST T_RP` $\rightarrow$ `PARAM_TAIL -> PARAM_LIST T_RP`, `PARAM_ARGS -> T_LP PARAM_TAIL`, `FUNC_HDR_PARAM -> FUNC_SIG PARAM_ARGS`
  * `PARAM T_COMMA PARAM_LIST` $\rightarrow$ `PARAM_REST -> T_COMMA PARAM_LIST`, `PARAM_LIST -> PARAM PARAM_REST`
* **Blok & Pernyataan (*Statement*):**
  * `T_LB STMT_LIST T_RB` $\rightarrow$ `BLOCK_BODY -> STMT_LIST T_RB`, `BLOCK -> T_LB BLOCK_BODY`
  * `T_INT T_ID T_ASSIGN EXPR T_SEMI` $\rightarrow$ `EXPR_SEMI -> EXPR T_SEMI`, `DECL_TAIL -> T_ASSIGN EXPR_SEMI`, `DECL_STMT -> FUNC_SIG DECL_TAIL`
  * `T_ID T_ASSIGN EXPR T_SEMI` $\rightarrow$ `ASSIGN_STMT -> T_ID DECL_TAIL`
  * `T_RETURN EXPR T_SEMI` $\rightarrow$ `RETURN_STMT -> T_RETURN EXPR_SEMI`
* **Percabangan & Perulangan (`if`, `else`, `while`):**
  * `T_IF T_LP COND T_RP BLOCK` $\rightarrow$ `COND_RP -> COND T_RP`, `COND_GRP -> T_LP COND_RP`, `IF_HDR -> T_IF COND_GRP`, `IF_STMT -> IF_HDR BLOCK`
  * `T_IF T_LP COND T_RP BLOCK T_ELSE BLOCK` $\rightarrow$ `IF_THEN -> IF_HDR BLOCK`, `ELSE_BLK -> T_ELSE BLOCK`, `IF_STMT -> IF_THEN ELSE_BLK`
  * `T_WHILE T_LP COND T_RP BLOCK` $\rightarrow$ `WHILE_HDR -> T_WHILE COND_GRP`, `WHILE_STMT -> WHILE_HDR BLOCK`
* **Kondisi & Ekspresi:**
  * `EXPR REL_OP EXPR` $\rightarrow$ `REL_TAIL -> T_REL EXPR`, `COND -> EXPR REL_TAIL`
  * `TERM ARITH_OP EXPR` $\rightarrow$ `ARITH_TAIL -> T_ARITH EXPR`, `EXPR -> TERM ARITH_TAIL`
  * `LPAREN EXPR RPAREN` $\rightarrow$ `EXPR_RP -> EXPR T_RP`, `TERM -> T_LP EXPR_RP`

---

## 3. Isi Berkas `grammar_cnf.txt`

Salin aturan berikut ke dalam berkas `grammar_cnf.txt` sesuai format spesifikasi proyek:

```text
# ==========================================
# Grammar CNF - Subset Bahasa C++ (int)
# Start Symbol: PROGRAM
# ==========================================

# --- 1. Program & Definisi Fungsi ---
PROGRAM -> FUNC_DEF PROGRAM
PROGRAM -> FUNC_HDR_EMPTY BLOCK
PROGRAM -> FUNC_HDR_PARAM BLOCK

FUNC_DEF -> FUNC_HDR_EMPTY BLOCK
FUNC_DEF -> FUNC_HDR_PARAM BLOCK

FUNC_HDR_EMPTY -> FUNC_SIG EMPTY_ARGS
FUNC_HDR_PARAM -> FUNC_SIG PARAM_ARGS
FUNC_SIG -> T_INT T_ID
EMPTY_ARGS -> T_LP T_RP
PARAM_ARGS -> T_LP PARAM_TAIL
PARAM_TAIL -> PARAM_LIST T_RP

# --- 2. Parameter Fungsi ---
PARAM_LIST -> PARAM PARAM_REST
PARAM_LIST -> T_INT T_ID
PARAM_REST -> T_COMMA PARAM_LIST
PARAM -> T_INT T_ID

# --- 3. Blok & Daftar Statement ---
BLOCK -> T_LB BLOCK_BODY
BLOCK_BODY -> STMT_LIST T_RB

STMT_LIST -> STMT STMT_LIST
STMT_LIST -> FUNC_SIG DECL_TAIL
STMT_LIST -> T_ID DECL_TAIL
STMT_LIST -> T_RETURN EXPR_SEMI
STMT_LIST -> IF_HDR BLOCK
STMT_LIST -> IF_THEN ELSE_BLK
STMT_LIST -> WHILE_HDR BLOCK

STMT -> FUNC_SIG DECL_TAIL
STMT -> T_ID DECL_TAIL
STMT -> T_RETURN EXPR_SEMI
STMT -> IF_HDR BLOCK
STMT -> IF_THEN ELSE_BLK
STMT -> WHILE_HDR BLOCK

# --- 4. Statement Deklarasi, Assignment, Return ---
DECL_STMT -> FUNC_SIG DECL_TAIL
ASSIGN_STMT -> T_ID DECL_TAIL
RETURN_STMT -> T_RETURN EXPR_SEMI
DECL_TAIL -> T_ASSIGN EXPR_SEMI
EXPR_SEMI -> EXPR T_SEMI

# --- 5. Kontrol Alur (if, else, while) ---
IF_STMT -> IF_HDR BLOCK
IF_STMT -> IF_THEN ELSE_BLK
IF_HDR -> T_IF COND_GRP
IF_THEN -> IF_HDR BLOCK
ELSE_BLK -> T_ELSE BLOCK

WHILE_STMT -> WHILE_HDR BLOCK
WHILE_HDR -> T_WHILE COND_GRP

COND_GRP -> T_LP COND_RP
COND_RP -> COND T_RP

# --- 6. Kondisi & Ekspresi ---
COND -> EXPR REL_TAIL
COND -> TERM ARITH_TAIL
COND -> T_LP EXPR_RP
COND -> ID
COND -> INT_LIT
REL_TAIL -> T_REL EXPR

EXPR -> TERM ARITH_TAIL
EXPR -> T_LP EXPR_RP
EXPR -> ID
EXPR -> INT_LIT
ARITH_TAIL -> T_ARITH EXPR

TERM -> T_LP EXPR_RP
TERM -> ID
TERM -> INT_LIT
EXPR_RP -> EXPR T_RP

# --- 7. Aturan Terminal (16 Token) ---
T_INT -> KW_INT
T_IF -> KW_IF
T_ELSE -> KW_ELSE
T_WHILE -> KW_WHILE
T_RETURN -> KW_RETURN
T_ID -> ID
T_ASSIGN -> ASSIGN
T_REL -> REL_OP
T_ARITH -> ARITH_OP
T_LP -> LPAREN
T_RP -> RPAREN
T_LB -> LBRACE
T_RB -> RBRACE
T_COMMA -> COMMA
T_SEMI -> SEMI
```

---

## 4. Simulasi Validasi pada Test Case

| Berkas Uji | Hasil Analisis Sintaksis (CYK) | Penjelasan Penelusuran Aturan |
| :--- | :---: | :--- |
| `acc_1.cpp` | **Accepted** | Header `int compute_total(int n, int limit)` direduksi menjadi `FUNC_HDR_PARAM`. Isi blok memuat `DECL_STMT` (`int total = 0;`), `WHILE_STMT` berisi `IF_STMT` dengan cabang `else` dan `ASSIGN_STMT`, serta diakhiri `RETURN_STMT` (`return total;`). Seluruh blok direduksi menjadi `BLOCK`, lalu bergabung dengan `FUNC_HDR_PARAM` menghasilkan `PROGRAM` di puncak tabel CYK. |
| `rej_cfg.cpp` | **Syntax Error** | Lolos tahap Multi-DFA, tetapi gagal pada baris ke-2 (`int x = 5` tanpa token `SEMI` sehingga tidak membentuk `EXPR_SEMI`) dan baris ke-3 (`if x == 5` tanpa tanda kurung `LPAREN`/`RPAREN` sehingga gagal membentuk `COND_GRP`). Sel puncak tabel CYK tidak memuat `PROGRAM`. |