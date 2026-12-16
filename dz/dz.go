package dz

import (
	"context"
	"fmt"
	"time"

	"github.com/loissascha/dzli"
)

type DZ struct {
	Client      *dzli.Client
	Configured  bool
	favorites   []dzli.Favorite
	playerInfos map[dzli.Target]*string
	discovery   *dzli.Discovery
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
		Client:      client,
		Configured:  configured,
		playerInfos: map[dzli.Target]*string{},
	}
}

func (dz *DZ) Discover() *dzli.Discovery {
	if dz.discovery == nil {
		d := dz.Client.Discover()
		dz.discovery = &d
	}
	return dz.discovery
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

func (dz *DZ) PlayerInfoString(target dzli.Target) *string {
	pi, found := dz.playerInfos[target]
	if found {
		return pi
	}

	s := "0/0"
	dz.playerInfos[target] = &s

	go func() {
		for {
			ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
			si, err := dz.Client.QueryInfo(ctx, target)
			if err != nil {
				fmt.Println("error getting player info", err)
				return
			}
			s = fmt.Sprintf("%d/%d", si.Players, si.MaxPlayers)
			time.Sleep(20 * time.Second)
		}
	}()

	return &s
}
