package docker

import "testing"

func TestParseDisk(t *testing.T) {
	got, err := parseDisk([]byte(`{"Type":"Images","Size":"1.246GB"}
{"Type":"Containers","Size":"4.887MB"}
{"Type":"Local Volumes","Size":"0B"}
{"Type":"Build Cache","Size":"935.6MB"}
`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != "2.2GB" {
		t.Errorf("total = %q, want 2.2GB", got.Total)
	}
	want := "Images: 1.246GB\nContainers: 4.887MB\nLocal Volumes: 0B\nBuild Cache: 935.6MB"
	if got.Detail != want {
		t.Errorf("detail = %q", got.Detail)
	}
}
