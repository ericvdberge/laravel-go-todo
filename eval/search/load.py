"""Prints SQL that inserts dataset.json's todos: python eval/search/load.py | psql "$DATABASE_URL"."""
import json, os

todos = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "dataset.json")))["todos"]
values = ",\n".join("('%s', false, now(), now())" % t.replace("'", "''") for t in todos)
print(f"insert into todos (title, completed, created_at, updated_at) values\n{values};")
