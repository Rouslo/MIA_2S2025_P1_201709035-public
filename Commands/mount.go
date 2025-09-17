package Commands

import (
	"MIA_2S2025_P1_201709035/Structs"
	"MIA_2S2025_P1_201709035/Tools"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Mount(entrada []string) string {
	fmt.Println("========================= Se Detecto un comando MOUNT =========================")
	var Name string
	var Path string
	ParametrosCorrectos := true
	Mensaje := ""

	for _, parametro := range entrada[1:] {
		tmp := strings.TrimRight(parametro, " ")
		values := strings.Split(tmp, "=")

		if len(values) != 2 {
			fmt.Println("ERROR de MOUNT: Valor incompatible ", values[1])
			return "ERROR de MOUNT: Valor incompatible " + values[1]
		}

		if strings.ToLower(values[0]) == "path" { //COMPROBAR PATH ------------------------------------------------------------
			Path = strings.ReplaceAll(values[1], "\"", "")
			_, err := os.Stat(Path)

			if os.IsNotExist(err) {
				fmt.Println("ERROR de MOUNT: El disco en -path no existe!")
				Mensaje = "ERROR de MOUNT: El disco en -path no existe!"
				ParametrosCorrectos = false
				break
			}

		} else if strings.ToLower(values[0]) == "name" { //COMPROBAR NAME ------------------------------------------------------
			Name = strings.ReplaceAll(values[1], "\"", "")
			Name = strings.TrimSpace(Name)

		} else {
			fmt.Println("ERROR de MOUNT: Parametro Incorrecto!", values[0])
			Mensaje = "ERROR de MOUNT: Parametro Incorrecto!" + values[0]
			ParametrosCorrectos = false
			break
		}
	}

	if ParametrosCorrectos { //CON LOS PARAMETROS CORRECTOS
		if Path != "" && Name != "" {
			/*Buscar el disco*/
			Disk, err := Tools.OpenFile(Path)
			if err != nil {
				fmt.Println("ERROR de MOUNT: No se pudo leer el disco")
				return "ERROR de MOUNT: No se pudo leer el disco"
			}

			/*Crear un mbr temporal */
			var mbr Structs.MBR
			if err := Tools.ReadObject(Disk, &mbr, 0); err != nil {
				return "ERROR de MOUNT: No se pudo crear MBR temporal"
			}
			defer Disk.Close()

			isMounted := true /*Variable para saber si ya esta montado*/
			for i := 0; i < 4; i++ {
				nombre := Structs.GetName(string(mbr.Partitions[i].Name[:]))
				if nombre == Name {
					isMounted = false
					if string(mbr.Partitions[i].Type[:]) != "E" {
						if string(mbr.Partitions[i].Status[:]) != "A" {
							var Id string
							var newLetter byte = 'A'
							counter := 1
							isModify := false /*Reconocer si hay particion*/

							/*Verificacion del path existente*/
							for k := 0; k < len(Structs.ParticionMontaje); k++ {
								if Structs.ParticionMontaje[k].MPath == Path {
									Structs.ParticionMontaje[k].Count = Structs.ParticionMontaje[k].Count + 1
									counter = int(Structs.ParticionMontaje[k].Count)
									newLetter = Structs.ParticionMontaje[k].Letra
									isModify = true
									break
								}
							}

							if !isModify {
								if len(Structs.ParticionMontaje) > 0 {
									newLetter = Structs.ParticionMontaje[len(Structs.ParticionMontaje)-1].Letra + 1
								}
								Structs.AddPath(Path, newLetter, 1)
							}

							Id = "59" + strconv.Itoa(counter) + string(newLetter) /*ID que identifica la particion*/
							fmt.Println("ID: Letter ", string(newLetter), " contador ", counter)

							/*Se agrega el struct de montada a la lista*/
							Structs.AddMontadas(Id, Path)

							/*Modificar la particion para montarla*/
							copy(mbr.Partitions[i].Status[:], "A")
							copy(mbr.Partitions[i].Id[:], Id)
							mbr.Partitions[i].Correlative = int32(counter)

							/*Guardar los cambios realizados*/
							if err := Tools.WriteObject(Disk, mbr, 0); err != nil {
								return "ERROR de MOUNT: No se pudo montar la particion"
							}
							fmt.Println("Se Montó la particion", Name, "Correctamente!")
							fmt.Println("-- Con ID: ", Id, " --")
							Mensaje = "Se Montó la particion: '" + Name + "' Correctamente!"
							fmt.Println("========================= FIN de comando MOUNT =========================")
						} else {
							fmt.Println("ERROR de MOUNT: Esta particion ya está montada!")
							return "ERROR de MOUNT: Esta particion ya está montada!"
						}
					} else {
						fmt.Println("ERROR de MOUNT: Imposible montar una particion extendida!")
						return "ERROR de MOUNT: Imposible montar una particion extendida!"
					}
				}
			}

			if isMounted {
				fmt.Println("ERROR de MOUNTED: No se pudo montar la particion porque no se encontro!")
				return "ERROR de MOUNTED: No se pudo montar la particion porque no se encontro!"
			}

		} else {
			fmt.Println("ERROR de MOUNT: El parametro -path o -name no fueron encontrados!")
			Mensaje = "ERROR de MOUNT: El parametro -path o -name no fueron encontrados!"
		}
	}
	return Mensaje
}
