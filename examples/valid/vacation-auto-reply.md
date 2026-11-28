# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/vacation-auto-reply.sieve"])
  d0>"vacation reply"]
  s0 -->|"vacation"| d0
  d1[("INBOX")]
  s0 -->|"implicit keep"| d1
```

## examples/valid/vacation\-auto\-reply\.sieve

- Requires: vacation
- Destinations: vacation, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/vacation-auto-reply.sieve"])
  n1{"not header :contains #quot;Precedence#quot; [#quot;bulk#quot;, #quot;list#quot;, #quot;junk#quot;]"}
  n0 --> n1
  n2["vacation :days 7 :subject #quot;Out of office#quot; :addresses [#quot;me@example.com#quot;, #quot;me@example.net#quot;] #quot;I am away until Monday and will reply wh…#quot;"]
  n1 -->|"yes"| n2
  n3(["end: implicit keep → INBOX"])
  n2 --> n3
  n1 -->|"no"| n3
```
