package Commands

import (
	"MIA_2S2025_P1_201709035/Structs"
	"MIA_2S2025_P1_201709035/Tools"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Fdisk(PARAMETROS []string) string {
	fmt.Println("========================= Se Detecto un comando FKDISK =========================")

	var size int
	var path string
	var name string
	unit := 1024
	Tipo := "P"
	fit := "W"
	Mensaje := ""

	var opcion int /*0 para crear, 1 para añadir, 2 para borrar*/
	ParametrosCorrectos := true
	initSize := false
	var errorSize string

	//VALIDAR QUE LOS PARAMETROS VENGAN CORRECTOS
	for _, parametro := range PARAMETROS[1:] {
		/*Eliminar espacios en blanco*/
		tmp2 := strings.TrimRight(parametro, " ")
		tmp := strings.Split(tmp2, "=")

		if len(tmp) != 2 {
			fmt.Println("ERROR de FDISK: EL primer parametro no se reconoce!")
			Mensaje = "ERROR de FDISK: EL primer parametro no se reconoce!"
			ParametrosCorrectos = false
			break
		}

		if strings.ToLower(tmp[0]) == "size" { //Comprobar Size------------------------------------------------------------------------
			initSize = true
			var err error
			size, err = strconv.Atoi(tmp[1])
			if err != nil {
				errorSize = tmp[1] /*Guardar parametro para reporte de error de ser necesario*/
			}

		} else if strings.ToLower(tmp[0]) == "path" { //Comprobar el path--------------------------------------------------------------
			path = tmp[1]
			nameDisk := strings.Split(path, "/")
			Disk := nameDisk[len(nameDisk)-1] /*Captura el nombre del disco*/

			_, err := os.Stat(path) /*Validar si el disco existe*/
			if os.IsNotExist(err) {
				fmt.Println("ERROR de FDISK: No se encontro ningun disco:", Disk)
				Mensaje = "ERROR de FDISK: No se encontro ningun disco: " + Disk
				ParametrosCorrectos = false
				break
			}

		} else if strings.ToLower(tmp[0]) == "name" { //Comprobar el Name --------------------------------------------------------------

			name = strings.ReplaceAll(tmp[1], "\"", "")
			name = strings.TrimSpace(name)

		} else if strings.ToLower(tmp[0]) == "unit" { //Comprobar el Unit ------------------------------------------------------------
			if strings.ToLower(tmp[1]) == "b" {
				unit = 1
			} else if strings.ToLower(tmp[1]) == "m" {
				unit = 1048576 /*Resultado de 1024*1024*/
			} else if strings.ToLower(tmp[1]) != "k" {
				fmt.Println("ERROR de FDISK: -unit solo acepta valores: b, k, m.")
				Mensaje = "ERROR de FDISK: -unit solo acepta valores: b, k, m."
				ParametrosCorrectos = false
				break
			}

		} else if strings.ToLower(tmp[0]) == "type" { //Comprobar el Type ---------------------------------------------------------------------
			if strings.ToLower(tmp[1]) == "e" {
				Tipo = "E"
			} else if strings.ToLower(tmp[1]) == "l" {
				Tipo = "L"
			} else if strings.ToLower(tmp[1]) != "p" {
				fmt.Println("ERROR de FDISK: -type solo acepta valores: e, l, p.")
				Mensaje = "ERROR de FDISK: -type solo acepta valores: e, l, p."
				ParametrosCorrectos = false
				break
			}

		} else if strings.ToLower(tmp[0]) == "fit" { //Comprobar el Fit -------------------------------------------------------------------------
			if strings.ToLower(tmp[1]) == "bf" {
				fit = "B"
			} else if strings.ToLower(tmp[1]) == "ff" {
				fit = "F"
			} else if strings.ToLower(tmp[1]) != "wf" {
				fmt.Println("ERROR de FDISK: -fit solo acepta valores: BF, FF, WF.")
				Mensaje = "ERROR de FDISK: -fit solo acepta valores: BF, FF, WF."
				ParametrosCorrectos = false
				break
			}

		} else {
			fmt.Println("ERROR de FDISK: Parametro no reconocido", tmp[0])
			Mensaje = "ERROR de FDISK: Parametro no reconocido" + tmp[0]
			ParametrosCorrectos = false
			break
		}
	}

	//Verificacion del size antes de la particion
	if opcion == 0 && ParametrosCorrectos { /* OPCION 0 CREACION */
		if initSize {
			if errorSize == "" { /*Si no hay error*/
				if size <= 0 {
					fmt.Println("ERROR de FDISK: -size deber ser de valor positivo")
					Mensaje = "ERROR de FDISK: -size deber ser de valor positivo"
					ParametrosCorrectos = false
				}
			} else { /* DEtectar solo un valor numero */
				fmt.Println("ERROR de FDISK: -size solo acepta valores numericos!")
				Mensaje = "ERROR de FDISK: -size solo acepta valores numericos!"
				ParametrosCorrectos = false
			}
		} else { /*Si el parametro size no fue declarado*/
			fmt.Println("ERROR de FDISK: El parametri -size No fue declarado!")
			Mensaje = "ERROR de FDISK: El parametri -size No fue declarado!"
			ParametrosCorrectos = false
		}
	}

	//Si todos los parametros son correctos, se hace la particion
	if ParametrosCorrectos {
		if path != "" && name != "" {
			/*Buscar el disco y cargarl*/
			pathFile := path
			Disk, err := Tools.OpenFile(pathFile)
			if err != nil {
				fmt.Println("ERROR de FDISK: No se pudo leer el disco")
				return "ERROR de FDISK: No se pudo leer el disco"
			}

			/*Creacion de MBR para cargar el disco*/
			var mbr Structs.MBR
			if err := Tools.ReadObject(Disk, &mbr, 0); err != nil {
				return "ERROR de FDISK: No se pudo cargar el MBR del disco"
			}

			/* CREACION DE LA PARTICION, OPCION 0***************************************************************************/
			if opcion == 0 {

				/*Revisar si no existe una particion extendida ya creada por si se elige esa opcion*/
				isExtend := false
				repeatName := true

				if Tipo == "E" {
					for i := 0; i < 4; i++ {
						tyPe := string(mbr.Partitions[i].Type[:])
						if tyPe != "E" {
							isExtend = true
						} else {
							isExtend = false
							repeatName = false
							fmt.Println("ERROR de FDISK: No se puede crear la nueva particion", name)
							fmt.Println("Ya existe una particion extendida!")
							Mensaje = "ERROR de FDISK: Ya existe una particion extendida"
							break
						}
					}
				}
				/*Comprobar si el nombre ya existe en las particiones para que no se repita*/
				if repeatName {
					for i := 0; i < 4; i++ {
						Nombre := Structs.GetName(string(mbr.Partitions[i].Name[:]))
						if Nombre == name {
							repeatName = false
							fmt.Println("ERROR de FDISK: La particion con nombre", name, "ya existe!")
							Mensaje = "ERROR de FDISK: La particion con nombre: '" + name + "' ya existe!"
							break
						}
					}
				}

				//CREACION DE LAS PARTICIONES PRIMARIAS O EXTENDIDA SIN LAS LOGICAS
				NewPartitionSize := size * unit
				SavePartition := false
				var newPart Structs.Partition

				if (Tipo == "P" || isExtend) && repeatName {
					/*isExtend nos indica si se trata de una particion extendida si esta en true -> "E"*/
					realMBRsize := int32(binary.Size(mbr)) /*Tamaño fisico del mbr*/

					//PRIMER AJUSTE - INSERTAR PARTICION*********************************************************************
					mbr, newPart = primerAjuste(mbr, Tipo, realMBRsize, int32(NewPartitionSize), name, fit)
					SavePartition = newPart.Size != 0

					if SavePartition {
						/*Reescribir el mbr*/
						if err := Tools.WriteObject(Disk, mbr, 0); err != nil {
							return "ERROR de FDISK: No se pudo reescribir el MBR"
						}

						/*Agrega el EBR en el disco con la particion*/
						if isExtend {
							var ebr Structs.EBR
							ebr.Start = newPart.Start
							ebr.Next = -1
							if err := Tools.WriteObject(Disk, ebr, int64(ebr.Start)); err != nil {
								return "ERROR de FDISK: No se pudo agregar el EBR con la particion"
							}
						}

						/*Verificacion de guardado*/
						var MBR2Temp Structs.MBR
						if err := Tools.ReadObject(Disk, &MBR2Temp, 0); err != nil {
							return "ERROR de FDISK: No se pudo guardar el MBR en la particion"
						}
						fmt.Println("\n La particion" + name + "se creo correctamente!")
						Mensaje = "La particion: " + name + " Se creó correctamente!"
						Structs.PrintMBR(MBR2Temp)
					} else {
						fmt.Println("ERROR de FDISK: No se pudo crear la particion! ")
						Mensaje = "ERROR de FDISK: No se pudo crear la particion!"
					}

				} /*ELSE IF PARA COLOCAR LAS PARTICIONES LOGICAS*/
				/*OPCION 1 AÑADIR Y SEGUIDO DE OPCION 2 ELIMINAR*/

			} else {
				fmt.Println("ERROR de FDISK: No se reconocio la operacion: 0 = crear, 1 = añadir, 2 = eliminar")
				Mensaje = "ERROR de FDISK: No se reconocio la operacion: Crear Particion"
			}

			//Cerrar el disco
			defer Disk.Close()
			fmt.Println("=============================== FIN DEL FDISK =====================================")
		} else {
			fmt.Println("ERROR de FDISK: El parametro letter o name no fue encontrado!")
			Mensaje = "ERROR de FDISK: El parametro letter o name no fue encontrado!"
		}
	}
	return Mensaje
}

func primerAjuste(mbr Structs.MBR, tipo string, MBRSize int32, NewpartSize int32, name string, fit string) (Structs.MBR, Structs.Partition) {
	var NuevaParte Structs.Partition
	var NullPart Structs.Partition

	/*TIPO DE PARTICION 1 - DONDE NO SE HA CREADO NADA*/
	if mbr.Partitions[0].Size == 0 {
		NuevaParte.SetInfo(tipo, fit, MBRSize, NewpartSize, name, 1)
		if mbr.Partitions[1].Size == 0 {
			if mbr.Partitions[2].Size == 0 {
				/*EVALUANDO CASO - PARTICION 4 NO EXISTE*/
				if mbr.Partitions[3].Size == 0 {
					if NewpartSize <= mbr.MbrSize-MBRSize {
						mbr.Partitions[0] = NuevaParte
					} else {
						NuevaParte = NullPart
						fmt.Println("ERROR de FDISK: Espacio insuficiente para crear particion!")
					}
				}
			}
		}
		/*TIPO DE PARTICION 2 - DONDE LA PARTICION 2 NO EXISTE*/
	} else if mbr.Partitions[1].Size == 0 {
		//Se salta a la particion 2 cuando no cabe en la particion 1
		NuevaParte.SetInfo(tipo, fit, mbr.Partitions[0].GetEnd(), NewpartSize, name, 2)
		if mbr.Partitions[2].Size == 0 {
			if mbr.Partitions[3].Size == 0 {
				if NewpartSize <= mbr.MbrSize-NuevaParte.Start {
					mbr.Partitions[1] = NuevaParte
				} else {
					NuevaParte = NullPart
					fmt.Println("ERROR de FDISK: No hay suficiente espacio")
				}
			}
		}
		/*TIPO DE PARTICION 3*/
	} else if mbr.Partitions[2].Size == 0 {
		//Se salta a la particion 3
		NuevaParte.SetInfo(tipo, fit, mbr.Partitions[0].GetEnd(), NewpartSize, name, 3)
		if mbr.Partitions[3].Size == 0 {
			if NewpartSize <= mbr.MbrSize-NuevaParte.Start {
				mbr.Partitions[2] = NuevaParte
			} else {
				NuevaParte = NullPart
				fmt.Println("ERROR de FDISK: No hay suficiente espacio")
			}
		}
		/*TIPO DE PARTICION 4*/
	} else if mbr.Partitions[3].Size == 0 {
		if NewpartSize <= mbr.MbrSize-mbr.Partitions[2].GetEnd() {
			//Se salta a la particion 4
			NuevaParte.SetInfo(tipo, fit, mbr.Partitions[0].GetEnd(), NewpartSize, name, 4)
			mbr.Partitions[3] = NuevaParte
		} else {
			NuevaParte = NullPart
			fmt.Println("ERROR de FDISK: No hay suficiente espacio!")
		}

	} else { /* CUANDO NO HAY ESPACIO EN NINGUN LUGAR */
		NuevaParte = NullPart
		fmt.Println("ERROR de FDISK: No hay suficiente espacio para crear la particion!")
	}

	return mbr, NuevaParte

}
