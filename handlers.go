package main

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
)

func CalculateHandler(w http.ResponseWriter, r *http.Request, units map[string]uint32) {
	r.ParseForm()

	dmg, _ := strconv.ParseFloat(r.FormValue("dmg"), 64)
	dps, _ := strconv.ParseFloat(r.FormValue("dps"), 64)
	hp, _ := strconv.ParseFloat(r.FormValue("hp"), 64)
	dmgUnit := r.FormValue("dmgUnit")
	hpUnit := r.FormValue("hpUnit")

	damage := BigNum{
		Value: dmg,
		Unit:  units[dmgUnit],
	}

	mob := BigNum{
		Value: hp,
		Unit:  units[hpUnit],
	}

	if dps == 0 {
		fmt.Fprint(w, "DPS не может быть 0")
		return
	}

	timeToKill := mob.Value * math.Pow10(int(mob.Unit-damage.Unit)) / (damage.Value * dps)
	fmt.Fprint(w, FormatTime(timeToKill))
}
