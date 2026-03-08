# Example Requirements Files

Position requirements are free-form markdown stored in `open-positions/<name>/requirements.md`. There is no required structure — write whatever gives the LLM enough context to evaluate a candidate accurately.

---

## Minimal example

```markdown
# Junior Frontend Engineer

- 1–2 years React experience
- Comfortable with TypeScript
- Able to build responsive UIs from Figma designs
- Nice to have: Next.js, Tailwind CSS
```

---

## Detailed example

```markdown
# Staff Data Engineer

## About the Team
We run a real-time analytics platform processing 5 TB/day. The stack is Spark, Kafka, dbt, and Snowflake on AWS.

## Must Have
- 7+ years data engineering experience
- Expert-level Python and SQL
- Production experience with Apache Spark (PySpark preferred)
- Experience designing and operating Kafka pipelines at scale
- Strong understanding of data modelling (star schema, Kimball methodology)
- Experience with dbt for transformation layer

## Strong Preference
- Experience with Snowflake or similar cloud data warehouse
- Prior work in a high-growth, data-intensive startup
- Familiarity with streaming/batch trade-off decisions
- Experience mentoring junior data engineers

## Culture Fit
- Communicates data problems clearly to non-technical stakeholders
- Writes documentation as a habit, not an afterthought
- Comfortable with ambiguity and changing priorities
```

---

## Tips for better evaluations

**Be specific about years of experience.** Vague requirements like "experienced in Go" produce vague evaluations. "4+ years production Go experience" gives the LLM a clear bar.

**Separate must-haves from nice-to-haves.** A candidate who meets all must-haves but none of the nice-to-haves should score differently from one who fails a must-have. Make this distinction explicit.

**Include seniority signals.** "Led a team of 5+ engineers" or "owned the on-call rotation" are concrete signals the LLM can match against resume content.

**Mention the tech stack.** If your stack is Python + FastAPI + PostgreSQL + Redis, say so. Generic "backend experience" requirements lead to generic evaluations.

**Avoid jargon without context.** If your process involves a proprietary system, describe what skills are needed to learn it — the LLM can't infer this from a name alone.

---

## Modifying requirements via API

Use the `PUT /positions/{name}` endpoint to update requirements without editing files directly. Always preview before confirming:

```bash
# Preview: add a new requirement
curl -X PUT http://localhost:8080/positions/backend-engineer \
  -H "Content-Type: application/json" \
  -d '{"mode": "append", "content": "- AWS Certified Solutions Architect preferred", "confirm": false}'

# Confirm: apply the change
curl -X PUT http://localhost:8080/positions/backend-engineer \
  -H "Content-Type: application/json" \
  -d '{"mode": "append", "content": "- AWS Certified Solutions Architect preferred", "confirm": true}'
```

See [API Reference](api.md#put-positionsname) for full documentation.
