package media

import "testing"

func TestCleValide(t *testing.T) {
	bonnes := []string{"07/01a29c84-9339-775f-9c68-df4f7bdbd207-640.webp", "07/01a29c84-9339-775f-9c68-df4f7bdbd207-partage.jpg"}
	mauvaises := []string{"../.env", "07/01a29c84-9339-775f-9c68-df4f7bdbd207-641.webp", "07/x-640.webp", "07/01a29c84-9339-775f-9c68-df4f7bdbd207-640.webp/../../secret"}
	for _, c := range bonnes {
		if !cleValide.MatchString(c) {
			t.Errorf("refusée : %s", c)
		}
	}
	for _, c := range mauvaises {
		if cleValide.MatchString(c) {
			t.Errorf("acceptée : %s", c)
		}
	}
}
