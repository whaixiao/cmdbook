package main

import "testing"

func TestCatalogIsValidAndUnique(t *testing.T) {
	cs, err := loadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) < 50 {
		t.Fatalf("catálogo sospechosamente pequeño: %d", len(cs))
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if seen[key(c)] {
			t.Errorf("duplicado: [%s] %s", c.Tech, c.Cmd)
		}
		seen[key(c)] = true
	}
}

func TestParseRejectsIncomplete(t *testing.T) {
	bad := []string{
		"commands: [{cmd: ls, desc: x}]",          // no tech
		"tech: x\ncommands: [{cmd: ls}]",          // no desc
		"tech: x\ncommands: []",                   // empty
		"tech: x\ncommands: [{cmd: ls, desc: [}]", // broken yaml
	}
	for _, b := range bad {
		if _, err := parseCatalogFile("t.yaml", []byte(b)); err == nil {
			t.Errorf("debería fallar: %q", b)
		}
	}
}

func TestSearch(t *testing.T) {
	cs := []Command{
		{Tech: "git", Cmd: "git rebase -i HEAD~3", Desc: "Reescribir commits"},
		{Tech: "git", Cmd: "git stash pop", Desc: "Recuperar stash"},
		{Tech: "docker", Cmd: "docker ps -a", Desc: "Listar contenedores"},
	}
	cases := []struct {
		q     string
		first string
		n     int
	}{
		{"git rebase", "git rebase -i HEAD~3", 1},
		{"rebse", "git rebase -i HEAD~3", 1}, // typo
		{"contenedores", "docker ps -a", 1},
		{"git", "", 2},
		{"nada-parecido", "", 0},
	}
	for _, c := range cases {
		got := search(cs, c.q, nil)
		if len(got) != c.n {
			t.Errorf("%q: %d resultados, quería %d", c.q, len(got), c.n)
			continue
		}
		if c.first != "" && got[0].Cmd != c.first {
			t.Errorf("%q: primero %q, quería %q", c.q, got[0].Cmd, c.first)
		}
	}
	// usage pushes the stash command above rebase for a tie
	got := search(cs, "git", map[string]int{key(cs[1]): 5})
	if got[0].Cmd != "git stash pop" {
		t.Errorf("el uso no sube el ranking: %q", got[0].Cmd)
	}
}

func TestIsDangerous(t *testing.T) {
	danger := []string{"rm -rf /tmp/x", "rm -r dir", "git push --force", "git push origin main -f",
		"git reset --hard HEAD~1", "git clean -fd", "DROP TABLE users;", "drop database x",
		"TRUNCATE TABLE t;", "DELETE FROM t WHERE id=1;", "docker system prune -a",
		"kubectl delete pod x", "docker compose down -v",
		"db.users.drop()", "db.dropDatabase()", "db.users.deleteMany({})", "db.users.updateMany({}, {$set: {a: 1}})",
		"mongorestore --drop backup/"}
	safe := []string{"git push", "git reset --soft HEAD~1", "rm file.txt", "docker ps -a",
		"SELECT * FROM t", "git commit --amend", "docker compose down", "terraform plan",
		"db.users.find({})", "db.users.updateOne({_id: 1}, {$set: {a: 1}})", "mongorestore backup/", "mvn clean package"}
	for _, c := range danger {
		if !isDangerous(c) {
			t.Errorf("debería ser peligroso: %q", c)
		}
	}
	for _, c := range safe {
		if isDangerous(c) {
			t.Errorf("no debería ser peligroso: %q", c)
		}
	}
}
