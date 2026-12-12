package store

import "testing"

func TestCategoryLookOptions(t *testing.T) {
	s, c := fixture(t)
	c.ShowPhotos, c.StrikeVetoed = true, true
	must(t, s.SaveCategory(c))
	got, err := s.Category(c.ID)
	must(t, err)
	if !got.ShowPhotos || !got.StrikeVetoed {
		t.Fatal("kept", got)
	}
	must(t, s.SetImage(Banner(c.ID), "image/png", []byte("x"), now))
	must(t, s.DeleteCategory(c.ID))
	if s.ImageAt(Banner(c.ID)) != 0 {
		t.Fatal("a category's banner goes with it")
	}
}

func TestVetoedCandidates(t *testing.T) {
	s, c := fixture(t)
	must(t, s.Veto(0, "cai"))
	must(t, s.Veto(c.ID, "bob"))
	must(t, s.Veto(c.ID, "zoe")) // never signed in: no candidate to strike
	v, err := s.Vetoed(*c, "ana")
	must(t, err)
	if len(v) != 2 || v[0].Login != "bob" || v[1].Login != "cai" {
		t.Fatal("the vetoed who would be candidates", v)
	}
	if v, _ := s.Vetoed(*c, "bob"); len(v) != 1 {
		t.Fatal("never the voter", v)
	}
}

func TestUserPhotos(t *testing.T) {
	s, _ := fixture(t)
	must(t, s.SetImage(UserPhoto("ana"), "image/jpeg", []byte("a"), now))
	must(t, s.SetImage(UserPhoto("bob"), "image/jpeg", []byte("b"), now))
	if m := s.ImagesAt("user:"); len(m) != 2 || m[UserPhoto("ana")] == 0 {
		t.Fatal("by prefix", m)
	}
	must(t, s.DeleteUser("ana", now))
	if s.ImageAt(UserPhoto("ana")) != 0 || s.ImageAt(UserPhoto("bob")) == 0 {
		t.Fatal("Delete my data takes the photo, only theirs")
	}
}
