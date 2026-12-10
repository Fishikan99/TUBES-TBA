## 1. dfaKeyword

$M = (Q, \Sigma, \delta, q_0, F)$, dengan $Q = \{q_0, \dots, q_{19}\}$, $\Sigma = \text{huruf}$, $F = \{q_3, q_4, q_8, q_{13}, q_{19}\}$.

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'lineColor': '#38bdf8', 'edgeLabelBackground': '#0f172a', 'primaryTextColor': '#f8fafc'}}}%%
flowchart LR
    start(( )) --> q0((q0))

    %% Jalur int & if
    q0 -->|i| q1((q1))
    q1 -->|n| q2((q2))
    q2 -->|t| q3(((q3<br/>int)))
    q1 -->|f| q4(((q4<br/>if)))

    %% Jalur else
    q0 -->|e| q5((q5))
    q5 -->|l| q6((q6))
    q6 -->|s| q7((q7))
    q7 -->|e| q8(((q8<br/>else)))

    %% Jalur while
    q0 -->|w| q9((q9))
    q9 -->|h| q10((q10))
    q10 -->|i| q11((q11))
    q11 -->|l| q12((q12))
    q12 -->|e| q13(((q13<br/>while)))

    %% Jalur return
    q0 -->|r| q14((q14))
    q14 -->|e| q15((q15))
    q15 -->|t| q16((q16))
    q16 -->|u| q17((q17))
    q17 -->|r| q18((q18))
    q18 -->|n| q19(((q19<br/>return)))

    %% Styling Warna & Bentuk
    classDef awal fill:none,stroke:none;
    classDef stateBiasa fill:#1e3a8a,stroke:#38bdf8,stroke-width:2px,color:#f8fafc;
    classDef stateAkhir fill:#065f46,stroke:#34d399,stroke-width:3px,color:#ecfdf5;

    class start awal;
    class q0,q1,q2,q5,q6,q7,q9,q10,q11,q12,q14,q15,q16,q17,q18 stateBiasa;
    class q3,q4,q8,q13,q19 stateAkhir;
```

| State | i | n | t | f | e | l | s | w | h | r | u | Token jika berhenti di sini |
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
