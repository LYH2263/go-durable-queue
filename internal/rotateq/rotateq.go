package rotateq
import "os"
type Segment struct { path string; f *os.File }
func Open(path string) (*Segment, error) {
	f, err := os.Create(path)
	if err != nil { return nil, err }
	return &Segment{path: path, f: f}, nil
}
func (s *Segment) Close() error { return s.f.Close() }
func Rotate(dir string, seg *Segment) error {
	if err := os.Remove(seg.path); err != nil { return err }
	return seg.Close()
}
