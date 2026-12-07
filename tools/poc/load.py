# 検証用：parse.py の JSON を Postgres に入れ、件数と「正解の選択肢がちょうど1つ」を SQL で確認する
import json, os, sys, psycopg
qs = json.load(open(sys.argv[1], encoding="utf-8"))
with psycopg.connect(os.environ["DATABASE_URL"]) as conn, conn.cursor() as cur:
    cur.execute("""
      CREATE TABLE questions (id serial PRIMARY KEY, subject_id smallint, year smallint, number smallint,
        sub_number smallint, lead text, body text NOT NULL, points smallint);
      CREATE TABLE choices (id serial PRIMARY KEY, question_id int REFERENCES questions(id), label text, body text NOT NULL, is_correct boolean);
    """)
    for q in qs:
        cur.execute("INSERT INTO questions (subject_id, year, number, sub_number, lead, body, points) VALUES (3, 2026, %s, %s, %s, %s, %s) RETURNING id",
                    (q["number"], q["sub_number"], q["lead"], q["body"], q["points"]))
        qid = cur.fetchone()[0]
        for c in q["choices"]:
            cur.execute("INSERT INTO choices (question_id, label, body, is_correct) VALUES (%s, %s, %s, %s)", (qid, c["label"], c["body"], c["label"] == q["answer"]))
    cur.execute("SELECT count(*) FROM questions"); print("questions:", cur.fetchone()[0])
    cur.execute("SELECT count(*) FROM choices"); print("choices:", cur.fetchone()[0])
    cur.execute("SELECT count(*) FROM (SELECT question_id FROM choices GROUP BY question_id HAVING count(*) FILTER (WHERE is_correct) = 1) t"); print("正解がちょうど1つの問題:", cur.fetchone()[0])
    cur.execute("SELECT sum(points) FROM questions"); print("配点合計:", cur.fetchone()[0])
