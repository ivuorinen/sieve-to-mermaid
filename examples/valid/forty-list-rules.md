# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/forty-list-rules.sieve"])
  d0[("Lists/list01")]
  s0 -->|"fileinto"| d0
  d1[("Lists/list02")]
  s0 -->|"fileinto"| d1
  d2[("Lists/list03")]
  s0 -->|"fileinto"| d2
  d3[("Lists/list04")]
  s0 -->|"fileinto"| d3
  d4[("Lists/list05")]
  s0 -->|"fileinto"| d4
  d5[("Lists/list06")]
  s0 -->|"fileinto"| d5
  d6[("Lists/list07")]
  s0 -->|"fileinto"| d6
  d7[("Lists/list08")]
  s0 -->|"fileinto"| d7
  d8[("Lists/list09")]
  s0 -->|"fileinto"| d8
  d9[("Lists/list10")]
  s0 -->|"fileinto"| d9
  d10[("Lists/list11")]
  s0 -->|"fileinto"| d10
  d11[("Lists/list12")]
  s0 -->|"fileinto"| d11
  d12[("Lists/list13")]
  s0 -->|"fileinto"| d12
  d13[("Lists/list14")]
  s0 -->|"fileinto"| d13
  d14[("Lists/list15")]
  s0 -->|"fileinto"| d14
  d15[("Lists/list16")]
  s0 -->|"fileinto"| d15
  d16[("Lists/list17")]
  s0 -->|"fileinto"| d16
  d17[("Lists/list18")]
  s0 -->|"fileinto"| d17
  d18[("Lists/list19")]
  s0 -->|"fileinto"| d18
  d19[("Lists/list20")]
  s0 -->|"fileinto"| d19
  d20[("Lists/list21")]
  s0 -->|"fileinto"| d20
  d21[("Lists/list22")]
  s0 -->|"fileinto"| d21
  d22[("Lists/list23")]
  s0 -->|"fileinto"| d22
  d23[("Lists/list24")]
  s0 -->|"fileinto"| d23
  d24[("Lists/list25")]
  s0 -->|"fileinto"| d24
  d25[("Lists/list26")]
  s0 -->|"fileinto"| d25
  d26[("Lists/list27")]
  s0 -->|"fileinto"| d26
  d27[("Lists/list28")]
  s0 -->|"fileinto"| d27
  d28[("Lists/list29")]
  s0 -->|"fileinto"| d28
  d29[("Lists/list30")]
  s0 -->|"fileinto"| d29
  d30[("Lists/list31")]
  s0 -->|"fileinto"| d30
  d31[("Lists/list32")]
  s0 -->|"fileinto"| d31
  d32[("Lists/list33")]
  s0 -->|"fileinto"| d32
  d33[("Lists/list34")]
  s0 -->|"fileinto"| d33
  d34[("Lists/list35")]
  s0 -->|"fileinto"| d34
  d35[("Lists/list36")]
  s0 -->|"fileinto"| d35
  d36[("Lists/list37")]
  s0 -->|"fileinto"| d36
  d37[("Lists/list38")]
  s0 -->|"fileinto"| d37
  d38[("Lists/list39")]
  s0 -->|"fileinto"| d38
  d39[("Lists/list40")]
  s0 -->|"fileinto"| d39
  d40[("INBOX")]
  s0 -->|"implicit keep"| d40
```

## examples/valid/forty\-list\-rules\.sieve

- Requires: fileinto, mailbox
- Destinations: fileinto Lists/list01, fileinto Lists/list02, fileinto Lists/list03, fileinto Lists/list04, fileinto Lists/list05, fileinto Lists/list06, fileinto Lists/list07, fileinto Lists/list08, fileinto Lists/list09, fileinto Lists/list10, fileinto Lists/list11, fileinto Lists/list12, fileinto Lists/list13, fileinto Lists/list14, fileinto Lists/list15, fileinto Lists/list16, fileinto Lists/list17, fileinto Lists/list18, fileinto Lists/list19, fileinto Lists/list20, fileinto Lists/list21, fileinto Lists/list22, fileinto Lists/list23, fileinto Lists/list24, fileinto Lists/list25, fileinto Lists/list26, fileinto Lists/list27, fileinto Lists/list28, fileinto Lists/list29, fileinto Lists/list30, fileinto Lists/list31, fileinto Lists/list32, fileinto Lists/list33, fileinto Lists/list34, fileinto Lists/list35, fileinto Lists/list36, fileinto Lists/list37, fileinto Lists/list38, fileinto Lists/list39, fileinto Lists/list40, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/forty-list-rules.sieve"])
  n1{"header :contains #quot;List-Id#quot; #quot;#lt;list01.lists.example.org#gt;#quot;"}
  n0 --> n1
  n2["fileinto :create #quot;Lists/list01#quot;"]
  n1 -->|"yes"| n2
  n3{"header :contains #quot;List-Id#quot; #quot;#lt;list02.lists.example.org#gt;#quot;"}
  n1 -->|"no"| n3
  n4["fileinto :create #quot;Lists/list02#quot;"]
  n3 -->|"yes"| n4
  n5{"header :contains #quot;List-Id#quot; #quot;#lt;list03.lists.example.org#gt;#quot;"}
  n3 -->|"no"| n5
  n6["fileinto :create #quot;Lists/list03#quot;"]
  n5 -->|"yes"| n6
  n7{"header :contains #quot;List-Id#quot; #quot;#lt;list04.lists.example.org#gt;#quot;"}
  n5 -->|"no"| n7
  n8["fileinto :create #quot;Lists/list04#quot;"]
  n7 -->|"yes"| n8
  n9{"header :contains #quot;List-Id#quot; #quot;#lt;list05.lists.example.org#gt;#quot;"}
  n7 -->|"no"| n9
  n10["fileinto :create #quot;Lists/list05#quot;"]
  n9 -->|"yes"| n10
  n11{"header :contains #quot;List-Id#quot; #quot;#lt;list06.lists.example.org#gt;#quot;"}
  n9 -->|"no"| n11
  n12["fileinto :create #quot;Lists/list06#quot;"]
  n11 -->|"yes"| n12
  n13{"header :contains #quot;List-Id#quot; #quot;#lt;list07.lists.example.org#gt;#quot;"}
  n11 -->|"no"| n13
  n14["fileinto :create #quot;Lists/list07#quot;"]
  n13 -->|"yes"| n14
  n15{"header :contains #quot;List-Id#quot; #quot;#lt;list08.lists.example.org#gt;#quot;"}
  n13 -->|"no"| n15
  n16["fileinto :create #quot;Lists/list08#quot;"]
  n15 -->|"yes"| n16
  n17{"header :contains #quot;List-Id#quot; #quot;#lt;list09.lists.example.org#gt;#quot;"}
  n15 -->|"no"| n17
  n18["fileinto :create #quot;Lists/list09#quot;"]
  n17 -->|"yes"| n18
  n19{"header :contains #quot;List-Id#quot; #quot;#lt;list10.lists.example.org#gt;#quot;"}
  n17 -->|"no"| n19
  n20["fileinto :create #quot;Lists/list10#quot;"]
  n19 -->|"yes"| n20
  n21{"header :contains #quot;List-Id#quot; #quot;#lt;list11.lists.example.org#gt;#quot;"}
  n19 -->|"no"| n21
  n22["fileinto :create #quot;Lists/list11#quot;"]
  n21 -->|"yes"| n22
  n23{"header :contains #quot;List-Id#quot; #quot;#lt;list12.lists.example.org#gt;#quot;"}
  n21 -->|"no"| n23
  n24["fileinto :create #quot;Lists/list12#quot;"]
  n23 -->|"yes"| n24
  n25{"header :contains #quot;List-Id#quot; #quot;#lt;list13.lists.example.org#gt;#quot;"}
  n23 -->|"no"| n25
  n26["fileinto :create #quot;Lists/list13#quot;"]
  n25 -->|"yes"| n26
  n27{"header :contains #quot;List-Id#quot; #quot;#lt;list14.lists.example.org#gt;#quot;"}
  n25 -->|"no"| n27
  n28["fileinto :create #quot;Lists/list14#quot;"]
  n27 -->|"yes"| n28
  n29{"header :contains #quot;List-Id#quot; #quot;#lt;list15.lists.example.org#gt;#quot;"}
  n27 -->|"no"| n29
  n30["fileinto :create #quot;Lists/list15#quot;"]
  n29 -->|"yes"| n30
  n31{"header :contains #quot;List-Id#quot; #quot;#lt;list16.lists.example.org#gt;#quot;"}
  n29 -->|"no"| n31
  n32["fileinto :create #quot;Lists/list16#quot;"]
  n31 -->|"yes"| n32
  n33{"header :contains #quot;List-Id#quot; #quot;#lt;list17.lists.example.org#gt;#quot;"}
  n31 -->|"no"| n33
  n34["fileinto :create #quot;Lists/list17#quot;"]
  n33 -->|"yes"| n34
  n35{"header :contains #quot;List-Id#quot; #quot;#lt;list18.lists.example.org#gt;#quot;"}
  n33 -->|"no"| n35
  n36["fileinto :create #quot;Lists/list18#quot;"]
  n35 -->|"yes"| n36
  n37{"header :contains #quot;List-Id#quot; #quot;#lt;list19.lists.example.org#gt;#quot;"}
  n35 -->|"no"| n37
  n38["fileinto :create #quot;Lists/list19#quot;"]
  n37 -->|"yes"| n38
  n39{"header :contains #quot;List-Id#quot; #quot;#lt;list20.lists.example.org#gt;#quot;"}
  n37 -->|"no"| n39
  n40["fileinto :create #quot;Lists/list20#quot;"]
  n39 -->|"yes"| n40
  n41{"header :contains #quot;List-Id#quot; #quot;#lt;list21.lists.example.org#gt;#quot;"}
  n39 -->|"no"| n41
  n42["fileinto :create #quot;Lists/list21#quot;"]
  n41 -->|"yes"| n42
  n43{"header :contains #quot;List-Id#quot; #quot;#lt;list22.lists.example.org#gt;#quot;"}
  n41 -->|"no"| n43
  n44["fileinto :create #quot;Lists/list22#quot;"]
  n43 -->|"yes"| n44
  n45{"header :contains #quot;List-Id#quot; #quot;#lt;list23.lists.example.org#gt;#quot;"}
  n43 -->|"no"| n45
  n46["fileinto :create #quot;Lists/list23#quot;"]
  n45 -->|"yes"| n46
  n47{"header :contains #quot;List-Id#quot; #quot;#lt;list24.lists.example.org#gt;#quot;"}
  n45 -->|"no"| n47
  n48["fileinto :create #quot;Lists/list24#quot;"]
  n47 -->|"yes"| n48
  n49{"header :contains #quot;List-Id#quot; #quot;#lt;list25.lists.example.org#gt;#quot;"}
  n47 -->|"no"| n49
  n50["fileinto :create #quot;Lists/list25#quot;"]
  n49 -->|"yes"| n50
  n51{"header :contains #quot;List-Id#quot; #quot;#lt;list26.lists.example.org#gt;#quot;"}
  n49 -->|"no"| n51
  n52["fileinto :create #quot;Lists/list26#quot;"]
  n51 -->|"yes"| n52
  n53{"header :contains #quot;List-Id#quot; #quot;#lt;list27.lists.example.org#gt;#quot;"}
  n51 -->|"no"| n53
  n54["fileinto :create #quot;Lists/list27#quot;"]
  n53 -->|"yes"| n54
  n55{"header :contains #quot;List-Id#quot; #quot;#lt;list28.lists.example.org#gt;#quot;"}
  n53 -->|"no"| n55
  n56["fileinto :create #quot;Lists/list28#quot;"]
  n55 -->|"yes"| n56
  n57{"header :contains #quot;List-Id#quot; #quot;#lt;list29.lists.example.org#gt;#quot;"}
  n55 -->|"no"| n57
  n58["fileinto :create #quot;Lists/list29#quot;"]
  n57 -->|"yes"| n58
  n59{"header :contains #quot;List-Id#quot; #quot;#lt;list30.lists.example.org#gt;#quot;"}
  n57 -->|"no"| n59
  n60["fileinto :create #quot;Lists/list30#quot;"]
  n59 -->|"yes"| n60
  n61{"header :contains #quot;List-Id#quot; #quot;#lt;list31.lists.example.org#gt;#quot;"}
  n59 -->|"no"| n61
  n62["fileinto :create #quot;Lists/list31#quot;"]
  n61 -->|"yes"| n62
  n63{"header :contains #quot;List-Id#quot; #quot;#lt;list32.lists.example.org#gt;#quot;"}
  n61 -->|"no"| n63
  n64["fileinto :create #quot;Lists/list32#quot;"]
  n63 -->|"yes"| n64
  n65{"header :contains #quot;List-Id#quot; #quot;#lt;list33.lists.example.org#gt;#quot;"}
  n63 -->|"no"| n65
  n66["fileinto :create #quot;Lists/list33#quot;"]
  n65 -->|"yes"| n66
  n67{"header :contains #quot;List-Id#quot; #quot;#lt;list34.lists.example.org#gt;#quot;"}
  n65 -->|"no"| n67
  n68["fileinto :create #quot;Lists/list34#quot;"]
  n67 -->|"yes"| n68
  n69{"header :contains #quot;List-Id#quot; #quot;#lt;list35.lists.example.org#gt;#quot;"}
  n67 -->|"no"| n69
  n70["fileinto :create #quot;Lists/list35#quot;"]
  n69 -->|"yes"| n70
  n71{"header :contains #quot;List-Id#quot; #quot;#lt;list36.lists.example.org#gt;#quot;"}
  n69 -->|"no"| n71
  n72["fileinto :create #quot;Lists/list36#quot;"]
  n71 -->|"yes"| n72
  n73{"header :contains #quot;List-Id#quot; #quot;#lt;list37.lists.example.org#gt;#quot;"}
  n71 -->|"no"| n73
  n74["fileinto :create #quot;Lists/list37#quot;"]
  n73 -->|"yes"| n74
  n75{"header :contains #quot;List-Id#quot; #quot;#lt;list38.lists.example.org#gt;#quot;"}
  n73 -->|"no"| n75
  n76["fileinto :create #quot;Lists/list38#quot;"]
  n75 -->|"yes"| n76
  n77{"header :contains #quot;List-Id#quot; #quot;#lt;list39.lists.example.org#gt;#quot;"}
  n75 -->|"no"| n77
  n78["fileinto :create #quot;Lists/list39#quot;"]
  n77 -->|"yes"| n78
  n79{"header :contains #quot;List-Id#quot; #quot;#lt;list40.lists.example.org#gt;#quot;"}
  n77 -->|"no"| n79
  n80["fileinto :create #quot;Lists/list40#quot;"]
  n79 -->|"yes"| n80
  n81(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n2 --> n81
  n4 --> n81
  n6 --> n81
  n8 --> n81
  n10 --> n81
  n12 --> n81
  n14 --> n81
  n16 --> n81
  n18 --> n81
  n20 --> n81
  n22 --> n81
  n24 --> n81
  n26 --> n81
  n28 --> n81
  n30 --> n81
  n32 --> n81
  n34 --> n81
  n36 --> n81
  n38 --> n81
  n40 --> n81
  n42 --> n81
  n44 --> n81
  n46 --> n81
  n48 --> n81
  n50 --> n81
  n52 --> n81
  n54 --> n81
  n56 --> n81
  n58 --> n81
  n60 --> n81
  n62 --> n81
  n64 --> n81
  n66 --> n81
  n68 --> n81
  n70 --> n81
  n72 --> n81
  n74 --> n81
  n76 --> n81
  n78 --> n81
  n80 --> n81
  n79 -->|"no"| n81
```
