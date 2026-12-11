package docker

import (
	"reflect"
	"testing"
)

func TestVolumes(t *testing.T) {
	c := fakeDocker(t, `if [ "$1" = volume ]; then
echo '{"Name":"pgdata","Driver":"local"}'
echo '{"Name":"pgdata2","Driver":"nfs"}'
else
echo '{"Names":"db","State":"running","Mounts":"/host/pgdata2,pgdata,pgdata"}'
echo '{"Names":"backup,web/db","State":"exited","Mounts":"pgdata"}'
echo '{"Names":"web","State":"running","Mounts":""}'
fi`)
	got, err := c.Volumes(t.Context())
	want := []Volume{
		{"pgdata", "local", []VolumeUse{{"db", true}, {"backup", false}}},
		{"pgdata2", "nfs", []VolumeUse{}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestVolumesNeverGuessesUnused(t *testing.T) {
	c := fakeDocker(t, `[ "$1" = volume ] && echo '{"Name":"pgdata","Driver":"local"}'`)
	if got, err := c.Volumes(t.Context()); err == nil {
		t.Fatalf("containers could not be listed, got %+v", got)
	}
}

func TestParseVolumeSizes(t *testing.T) {
	got, err := parseVolumeSizes([]byte(`[{"Name":"a","Size":"76.49MB","Links":"1"},{"Name":"b","Size":"0B"},{"Name":"c","Size":"N/A"}]` + "\n"))
	if err != nil || !reflect.DeepEqual(got, map[string]string{"a": "76.49MB", "b": "0B"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if got, err := parseVolumeSizes([]byte("null\n")); err != nil || len(got) != 0 {
		t.Errorf("no volumes: got %v, %v", got, err)
	}
	if _, err := parseVolumeSizes([]byte("garbage")); err == nil {
		t.Error("want error on garbage")
	}
}
