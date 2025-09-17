package Structs

import (
	"fmt"
	"strings"
)

var ParticionMontaje []Mount

type Mount struct {
	MPath string
	Letra byte
	Count int
}

/*Conteo de discos montados*/
func AddPath(path string, letra byte, count int) {
	ParticionMontaje = append(ParticionMontaje,
		Mount{MPath: path, Letra: letra, Count: count})
}

/*Almacenar información de discos montados*/
var DiscosMontados []yaMount

type yaMount struct {
	Id   string
	Path string
}

func AddMontadas(id string, path string) {
	DiscosMontados = append(DiscosMontados,
		yaMount{Id: id, Path: path})
}

func PrintMontadas() string {
	var MountName []string
	Mensaje := ""
	if len(DiscosMontados) == 0 {
		fmt.Println("No hay particiones montadas")
		return "No hay particiones montadas"
	} else {
		fmt.Println("--MOSTRANDO LOS DISCOS MONTADOS--")
		Mensaje += "*-*-*-*-*-*-*-*-*-*-*-*- DISCOS MONTADOS -*-*-*-*-*-*-*-*-*-*-*-*-* \n"
		for i := 0; i < len(DiscosMontados); i++ {
			Mensaje += "Id: " + DiscosMontados[i].Id + "\n"
			MountName = strings.Split(DiscosMontados[i].Path, "/")
			Mensaje += "DISK: " + MountName[len(MountName)-1] + "\n"
			Mensaje += "---------------------------------------------------------------- \n"
		}
		Mensaje += "*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-*-* \n"
	}
	return Mensaje
}
