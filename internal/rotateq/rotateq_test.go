package rotateq_test
import ("path/filepath"; "testing"; "github.com/LYH2263/go-durable-queue/internal/rotateq")
func TestRotateCloseBeforeRemove(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "q.log")
	seg, err := rotateq.Open(p)
	if err != nil { t.Fatal(err) }
	if err := rotateq.Rotate(dir, seg); err != nil { t.Fatal(err) }
}
