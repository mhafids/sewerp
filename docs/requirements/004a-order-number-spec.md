# SewERP — Order & SPK Number Specification

> **Standard**: `base36({YYYYMMDD}{2digit_seq}{5digit_random})`  
> **Prefix**: None (pure Base-36 string)  
> **Output Length**: Strictly 10 Characters `[0-9A-Z]{10}`  
> **Application Scope**: Order Number (`ordering.orders.order_number`) & SPK Number (`production.productions.spk_number`)  
> **Collision Protocol**: If generated number exists in the target entity table, increment sequence (`seq = seq + 1`)  
> **Cross-Reference**: [003-business-status-flow.md](file:///home/hikuga/SewERP/docs/requirements/003-business-status-flow.md)  

---

## 1. Quick Specification Card

| Property | Definition | Detail / Constraint |
| :--- | :--- | :--- |
| **Formula** | `base36({YYYYMMDD}{2digit_seq}{5digit_random})` | $N = (\text{YYYYMMDD} \times 10^7) + (\text{seq} \times 10^5) + \text{random}$ |
| **Output String** | 10 Alphanumeric Characters | Example: `1ZTI8TUUYR` (No prefix, e.g. no `ORD-` or `SPK-`) |
| **Alphabet** | Base-36 Radix ($\Sigma$) | `0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ` |
| **Character Invariance** | Fixed 10 chars for 2024–2099 | Mathematical invariant: $36^9 < N < 36^{10}$ |
| **Case Policy** | Upper-case canonical | Case-insensitive lookup |
| **Sequence Rule** | Add sequence if number exists | If database match found $\rightarrow \text{seq} = \text{seq} + 1$ |
| **Daily Space** | $10{,}000{,}000$ unique combinations | 100 sequences ($00\dots99$) $\times$ $100{,}000$ randoms |
| **Target Entities** | Orders & SPK (Jobs) | Orders: `orders.order_number`<br>SPK: `productions.spk_number` |

---

## 2. Integer Composition (15 Decimal Digits)

The underlying integer $N$ contains exactly 15 decimal digits formed by concatenating three discrete operational components:

$$N = (\text{YYYYMMDD} \times 10{,}000{,}000) + (\text{seq} \times 100{,}000) + \text{random}$$

```
Structure: [ YYYYMMDD ] [ SS ] [ RRRRR ]
Example:     20261108      01     48291   ──► 202611080148291
```

### Component Breakdown
1. **`YYYYMMDD` (8 Digits)**:
   - Calendar date in workshop local timezone (`Asia/Jakarta`, WIB, UTC+7).
   - Range: `20240101` to `20991231`.
2. **`2digit_seq` (2 Digits)**:
   - Sequence index for the active day (`00` to `99`).
   - Starts at initial sequence (e.g. `01`).
   - If the generated order number already exists in the database, sequence is incremented: $\text{seq} = \text{seq} + 1$.
3. **`5digit_random` (5 Digits)**:
   - Uniform random integer between `00000` and `99999` ($100{,}000$ entropy pool per sequence slot).

---

## 3. Database Check & Sequence Increment Workflow

When an order is confirmed, the system verifies uniqueness against the database. If an order number already exists in the database, the sequence is incremented.

```mermaid
flowchart TD
    A[Order Confirmation Triggered] --> B[Read Current Date: YYYYMMDD]
    B --> C[Set Initial Sequence: seq = 01]
    C --> D[Generate 5-Digit Random: 00000..99999]
    D --> E["Calculate N = (YYYYMMDD * 10^7) + (seq * 10^5) + random"]
    E --> F["Encode Base-36: order_number = base36(N)"]
    F --> G{Exists in Database?}
    G -->|No: Available| H[Assign order_number to Order & Commit]
    G -->|Yes: Already in Database| I{seq < 99?}
    I -->|Yes| J[Add Sequence: seq = seq + 1] --> D
    I -->|No: Overflow| K[Escalate Error: Daily Sequence Limit Reached]
    H --> L([Order Confirmed Successfully])
```

### Step-by-Step Generation Protocol
1. **Date Resolution**: Obtain current local date `YYYYMMDD`.
2. **Initial Sequence**: Initialize sequence counter (`seq = 01` or next available sequential slot).
3. **Entropy Generation**: Draw uniform random integer $R \in [00000, 99999]$.
4. **Base-36 Transformation**: Compute 15-digit integer $N$ and convert to 10-character Base-36 string.
5. **Database Availability Verification**:
   - Query database for existence of `order_number`.
   - **Case A (Unique / Not Found)**: Proceed with database commit.
   - **Case B (Already Exists in DB)**: Increment sequence counter:
     $$\text{seq}_{\text{new}} = \text{seq}_{\text{current}} + 1$$
     Recompute integer $N$ with new sequence and re-verify against database.

---

## 4. Mathematical Invariants & Sample Encodings

### 4.1 Length Guarantee
- $36^9 = 101{,}559{,}956{,}668{,}416$ (Upper limit of 9-character Base-36 numbers).
- $36^{10} = 3{,}656{,}158{,}440{,}062{,}976$ (Upper limit of 10-character Base-36 numbers).
- For all dates from 2024 to 2099:
  $$36^9 < 20{,}240{,}101{,}000{,}000 \le N \le 20{,}991{,}231{,}999{,}999 < 36^{10}$$
- **Result**: The string length is guaranteed to be **always exactly 10 characters**.

### 4.2 Encodings and Sequence Increments
| Date | Sequence (`seq`) | Random | Decimal Integer $N$ | Base-36 Order Number | DB Status | Action |
| :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `20261108` | `01` | `48291` | `202611080148291` | `1ZTI8TUUYR` | Exists in DB | Add sequence $\rightarrow \text{seq} = 02$ |
| `20261108` | `02` | `11054` | `202611080211054` | `1ZTI8TVG16` | Available | Assigned & Saved |
| `20261108` | `03` | `88201` | `202611080388201` | `1ZTI8TWZ5L` | Available | Assigned & Saved |
| `20270115` | `01` | `77123` | `202701150177123` | `1ZV50O3XZV` | Available | Assigned & Saved |

---

## 5. Bidirectional Decoding (Zero DB Metadata Recovery)

Any 10-character order number can be mathematically decoded back to its source metadata:

$$\text{Integer } N = \text{Base36Decode}(\text{order\_number})$$

$$\text{Random} = N \pmod{100{,}000}$$

$$\text{Sequence} = \left(\lfloor N / 100{,}000 \rfloor\right) \pmod{100}$$

$$\text{YYYYMMDD} = \lfloor N / 10{,}000{,}000 \rfloor$$

### Decoding Example
- Given Order Number: `1ZTI8TUUYR`
- Decoded Integer $N$: `202611080148291`
- Extracted Date: `20261108` (8 November 2026)
- Extracted Sequence: `01`
- Extracted Random: `48291`

---

## 6. Physical & Operational Ergonomics

1. **Garment Polybag & Size Labels**:
   - 10 characters fit on standard $30 \times 20\,\text{mm}$ thermal label stock.
   - High readability alongside 1D/2D barcodes (Code-128, DataMatrix, QR).
2. **Verbal Readout Protocol**:
   - Spoken in two blocks of 5 characters:
     - Example `1ZTI8TUUYR`: *"Satu - Z - T - I - Delapan"* (jeda) *"T - U - U - Y - R"*.
3. **Database Schema Constraints**:
   - Order Column: `ordering.orders(order_number)`
   - SPK Column: `production.productions(spk_number)`
   - Data type: String of length 10 (`VARCHAR(10)`)
   - Constraints: Primary uniqueness constraint (`UNIQUE`), not null (`NOT NULL`), alphanumeric uppercase pattern check (`[0-9A-Z]{10}`).
   - Relational Snapshotting: `production.productions` also stores `order_number_snapshot VARCHAR(10) NOT NULL` to preserve direct traceability to the parent order.
