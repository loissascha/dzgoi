package dz

import "github.com/loissascha/dzli"

type DZ struct {
	Client      *dzli.Client
	Configured  bool
	favorites   []dzli.Favorite
	playerInfos map[dzli.Target]string
}

func NewDZ() *DZ {
	client, err := dzli.Open()
	if err != nil {
		panic(err)
	}

	configured, err := client.IsConfigured()
	if err != nil {
		panic(err)
	}

	return &DZ{
		Client:     client,
		Configured: configured,
	}
}

func (dz *DZ) ResetFavorites() {
	dz.favorites = nil
}

func (dz *DZ) Favorites() ([]dzli.Favorite, error) {
	if dz.favorites != nil {
		return dz.favorites, nil
	}

	var err error
	dz.favorites, err = dz.Client.Favorites()
	return dz.favorites, err
}

func (dz *DZ) PlayerInfoString(target dzli.Target) string {
	return ""
}
