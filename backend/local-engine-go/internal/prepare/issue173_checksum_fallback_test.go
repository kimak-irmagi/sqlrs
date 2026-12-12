// Audited reuse: issue173-completion-program-2026-12-07.md common planning.
package prepare

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// Malformed DATABASECHANGELOG text does not supply checksum metadata. Keep
// the complete raw SQL body and its independently computed hash as fallback.
func TestIssue174LiquibaseMalformedChecksumMetadata(t *testing.T) {
	for _, line := range []string{
		"INSERT INTO databasechangelog (ID, MD5SUM VALUES ('1','9:abc');",
		"INSERT INTO databasechangelog (ID, MD5SUM) VALUES '1','9:abc';",
		"INSERT INTO databasechangelog (ID, MD5SUM) VALUES ('1','9:abc';",
		"INSERT INTO databasechangelog (ID, MD5SUM) VALUES ('1');",
	} {
		t.Run(fmt.Sprintf("form_%d", len(line)), func(t *testing.T) {
			body := "SELECT 1;\n" + line
			got, err := parseLiquibaseUpdateSQL("-- Changeset db/input.sql::one::author\n" + body)
			sum := sha256.Sum256([]byte(body))
			if err != nil || len(got) != 1 || got[0].Path != "db/input.sql" || got[0].ID != "one" || got[0].Author != "author" || got[0].SQL != body || got[0].Checksum != "" || got[0].SQLHash != fmt.Sprintf("%x", sum) || liquibaseChangesetHash(got[0]) != got[0].SQLHash {
				t.Fatal("malformed checksum metadata replaced the complete SQL fallback", err)
			}
		})
	}
	valid := "INSERT INTO databasechangelog (ID, MD5SUM) VALUES ('1','9:abc');"
	got, err := parseLiquibaseUpdateSQL("-- Changeset db/input.sql::one::author\n" + valid)
	if err != nil || len(got) != 1 || got[0].Checksum != "9:abc" || !strings.Contains(got[0].SQL, valid) {
		t.Fatal("valid checksum control did not survive malformed observations", err)
	}
}
