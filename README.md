<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/hero-dark.svg" />
  <source media="(prefers-color-scheme: light)" srcset="./assets/hero-light.svg" />
  <img alt="Gabriel A. S. Braga — Software Engineer | Backend, Distributed Systems &amp; Cybersecurity" src="./assets/hero-dark.svg" width="100%" />
</picture>

> [!IMPORTANT]
> **Backend & Distributed Systems Engineer** (4+ yrs) architecting mission-critical, high-throughput event-driven platforms and cloud-native security systems on **AWS**. Currently engineering scalable cybersecurity and data protection platforms at **Itaú Unibanco** (Latin America's largest financial institution); previously **Technical Owner** & **Interim Tech Lead** at **Axur** (Digital Risk Protection & Threat Intelligence).

### Architecture Blueprint — How I Design at Scale

```mermaid
flowchart LR
    A["High-Volume Ingestion"] --> B["Edge Deduplication<br/>FinOps Cost Control"]
    B --> C["Event Bus & Backpressure<br/>SQS · SNS · RabbitMQ"]
    C --> D["Concurrent Workers<br/>Go · Java · Non-Blocking I/O"]
    D --> E["Real-Time ML Scoring<br/>False-Positive Reduction"]
    D --> F["Custom DSL & Compiler<br/>Lexer · Parser · AST"]
    E --> G[("Storage & Indexing<br/>DynamoDB · PostgreSQL<br/>Elasticsearch · Redis")]
    F --> G
    G -.-> H["End-to-End Telemetry<br/>Datadog · SLOs · RFCs"]

```

### Selected Production Impact

| System & Domain | Verified Scale & Outcome | Architecture & Stack |
| --- | --- | --- |
| **Cloud-Native Threat Inspection**<br><br>*Itaú Unibanco · Cybersecurity* | Scaled peak load throughput **~19x** (**~130 → 2,500+ req/s**), replacing a blocking monolith with FinOps efficiency | `Go` `AWS (ECS, S3, SQS, SNS, DynamoDB)` `EDA` `Backpressure` `Datadog` |
| **Detection Ecosystem Re-Architecture**<br><br>*Axur · Digital Risk Protection* | Co-engineered **~15,000x** monthly capacity growth (**1M/mo → 500M+ detections/day**) with high availability | `Java` `Kotlin` `Python` `Apache Spark` `Redis` `AWS` |
| **Edge Deduplication Engine**<br><br>*Axur · Ingestion & FinOps* | Filtered redundant leak events at the ingestion boundary, substantially cutting cloud storage & downstream compute spend | `Distributed Caching` `Redis` `High-Throughput Pipelines` `FinOps` |
| **Distributed Signal Orchestrator**<br><br>*Axur · Data Leakage Squad* | Processed **~100M threat signals/month** with tenant correlation, metadata enrichment, and lower detection latency | `Java (Spring Boot)` `RabbitMQ` `DDD` `TDD` `Microservices` |
| **Custom Search DSL & Compiler**<br><br>*Axur · Investigation API* | Built a query language & compiler from scratch (**lexer, parser, AST, execution engine**), expanding analytics & cutting support tickets | `Compiler Design` `Elasticsearch` `PostgreSQL` `RESTful APIs` |
| **Secret Detection & Real-Time ML**<br><br>*Axur · Technical Owner* | Integrated real-time ML inference into the distributed pipeline, drastically reducing false positives; led roadmap & RFC API standards | `Technical Ownership` `ML Integration` `Markdown RFCs` `Opsgenie` |

### Live Engineering Telemetry

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/telemetry-dark.svg" />
  <source media="(prefers-color-scheme: light)" srcset="./assets/telemetry-light.svg" />
  <img alt="Live GitHub Engineering Telemetry generated daily in Go" src="./assets/telemetry-dark.svg" width="100%" />
</picture>
<sub>Generated daily via a zero-dependency Go binary (<code>cmd/profilegen</code>) running on a SHA-pinned, least-privilege GitHub Actions workflow.</sub>

### Core Tech Stack & Foundations

| Layer | Technologies & Engineering Practices |
| --- | --- |
| **Languages** | `Go (Golang)` · `Java` · `Python` · `Kotlin` · `C / C++` |
| **Architecture** | Distributed Systems · Event-Driven Architecture (EDA) · Microservices · System Design · DDD · TDD · Clean Architecture · Concurrency & Backpressure · Custom DSLs & Compilers |
| **Cloud (AWS)** | ECS · Fargate · EC2 · Lambda · S3 · SQS · SNS · DynamoDB · RDS · ElastiCache · Route 53 · NLB · IAM · KMS · CloudFormation · GuardDuty |
| **Data & Messaging** | PostgreSQL · MySQL · DynamoDB · Redis · Elasticsearch · RabbitMQ · Apache Spark · AWS SQS / SNS |
| **Security & Ops** | Docker · GitHub Actions · Datadog · FinOps · Data Loss Prevention (DLP) · CASB · Cloud Security · Liquibase · SonarQube · Opsgenie · ML Pipeline Integration |

<details>
  <summary><strong>Academic Foundations, Competitive Programming & Leadership</strong></summary>

  * **B.E. in Computer Engineering** — Federal University of Technology - Paraná (**UTFPR**, Graduated Dec 2023).
  * **ICPC / SBC Regional Programming Marathon** — **8th Place** (Paraná Regional, 2020), grounded in Data Structures, Algorithms, Graph Theory, and Dynamic Programming.
  * **Undergraduate Scientific Research (3 years)** — Digital control algorithms and electronic power management for renewable energy microgrids (C/C++), with published academic work on LCL-filter three-phase inverters.
  * **Leadership & Governance** — Led cross-team System Design and architectural governance across partner teams (Itaú Unibanco); served as Technical Owner & Interim Tech Lead (Axur); former Academic Center Treasurer and Programming Fundamentals Student Mentor (UTFPR).

</details>

<div align="center">
  <a href="https://www.linkedin.com/in/gabriel-a-s-braga">
  <picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/cta-linkedin-dark.svg" />
  <source media="(prefers-color-scheme: light)" srcset="./assets/cta-linkedin-light.svg" />
  <img alt="Connect with Gabriel A. S. Braga on LinkedIn" src="./assets/cta-linkedin-dark.svg" width="320" />
  </picture>
  </a>
  <br />
  <sub>Open to Senior / Staff-track Backend & Distributed Systems discussions · São Paulo, Brazil (Global Remote & Relocation)</sub>
</div>

---
