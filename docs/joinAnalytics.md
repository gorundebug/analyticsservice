# Pipeline: joinAnalytics

```mermaid
flowchart LR
  subgraph ext[" "]
    style ext fill:#f5f5f5,stroke:#bbb,stroke-dasharray:4
    s7["Split Analytics Orders"]
    s8["Split Analytics Payments"]
  end
  s20("Join Order Payment Analytics
AnalyticsResult")
  s21{{"Key Orders For Join
AnalyticsEvent"}}
  s22{{"Key Payments For Join
AnalyticsEvent"}}
  s23[\"Write Joined Analytics
AnalyticsResult"/]
  s21 --> s20
  s22 --> s20
  s7 -.-> s21
  s8 -.-> s22
  s20 --> s23
```
