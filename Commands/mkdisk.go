package Commands

import (
	"MIA_2S2025_P1_201709035/Structs"
	"MIA_2S2025_P1_201709035/Tools"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func Mkdisk(PARAMETROS []string) string {
	fmt.Println("========================= Se Detecto un comando MKDISK =========================")

	var size int
	var path string
	fit := "F"
	unit := 1048576 /*POR DEFECTO SON MEGABYTES*/
	paramCorrectos := true
	InitSize := false
	InitPath := false
	Mensaje := ""

	for _, parametro := range PARAMETROS[1:] { //COMPRIBAR QUE LOS PARAMETROS NO CONTENGAN ERRORES -----------------------------------
		tmp2 := strings.TrimRight(parametro, " ") //ELIMINAR LOS ESPACIOS EN BLANCO
		tmp := strings.Split(tmp2, "=")           //DIVIDIR EL PARAMETRO Y EL VALOR QUE TENGA ASOCIADO, ANALIZA CADA PARAMETRO

		if len(tmp) != 2 { //SI VIENE MAS DE ALGUN VALOR DESPUES DEL PARAMETRO SE LANZA UN ERROR
			fmt.Println("ERROR Mkdisk: Valor no valido dentro del parametro: ", tmp[0])
			Mensaje = "ERROR Mkdisk: Valor no valido dentro del parametro: " + tmp[0]
			paramCorrectos = false
			break
		}

		if strings.ToLower(tmp[0]) == "size" { //COMPROBAR EL SIZE ----------------------------------------------------------
			InitSize = true
			var err error
			size, err = strconv.Atoi(tmp[1]) /*PARSEAR EL VALOR DEL STRING A UN ENTERO*/

			if err != nil {
				fmt.Println("ERROR Mkdisk: el parametro -size debe ser un numero entero y no: ", tmp[1]) /*ERROR DE NUMERO NO ENTERO*/
				Mensaje = "ERROR Mkdisk: el parametro -size debe ser un numero entero y no: " + tmp[1]
				paramCorrectos = false
				break
			} else if size <= 0 { /*ERROR DE NUMERO MENOR A 0*/
				fmt.Println("ERROR Mkdisk: el valor de -size debe ser mayor a 0 y no: ", tmp[1])
				Mensaje = "ERROR Mkdisk: el valor de -size debe ser mayor a 0 y no: " + tmp[1]
				paramCorrectos = false
				break
			}

		} else if strings.ToLower(tmp[0]) == "fit" { //COMPROBAR EL FIT -------------------------------------------------------
			/*Ver cual es el fit declarado y asignarselo o dejarlo por defecto*/
			if strings.ToLower(tmp[1]) == "bf" {
				fit = "B"
			} else if strings.ToLower(tmp[1]) == "wf" {
				fit = "W"
			} else if strings.ToLower(tmp[1]) != "ff" {
				fmt.Println("ERROR Mkdisk: en -fit Solo acepta Valores: BF, FF o WF. No: ", tmp[1])
				Mensaje = "ERROR Mkdisk: en -fit Solo acepta Valores: BF, FF o WF. No: " + tmp[1]
				paramCorrectos = false
				break
			}

		} else if strings.ToLower(tmp[0]) == "unit" { //COMPROBAR EL UNIT ----------------------------------------------------------
			/*Si el tamaño son kilobytes*/
			if strings.ToLower(tmp[1]) == "k" {
				unit = 1024
				/*Si el tamaño son megabytes*/
			} else if strings.ToLower(tmp[1]) != "m" {
				fmt.Println("ERROR Mkdisk: en -unit Solo acepta Valores: k, m. No: ", tmp[1])
				Mensaje = "ERROR Mkdisk: en -unit Solo acepta Valores: k, m. No: " + tmp[1]
				paramCorrectos = false
				break
			}

		} else if strings.ToLower(tmp[0]) == "path" { //COMPROBAR EL PATH ----------------------------------------------------------
			InitPath = true
			path = tmp[1]

		} else { //ERROR POR SI VIENE UN PARAMETRO DISTINTO A LOS REQUERIDOS -------------------------------------------------
			fmt.Println("ERROR Mkdisk: Se ingreso un parametro desconocido: ", tmp[0])
			Mensaje = "ERROR Mkdisk: Se ingreso un parametro desconocido: " + tmp[0]
			paramCorrectos = false
			break
		}
	}

	if paramCorrectos { //SI LOS PARAMETROS VIENEN CORRECTOS ENTONCES SE PROCEDE A CREAR EL DISCO ----------------------------------
		/*Comprobar si el -size se inicializó*/
		if InitSize && InitPath {
			tamano := size * unit

			/*Capturar el nombre del disco*/
			DiskName := strings.Split(path, "/")
			Disk := DiskName[len(DiskName)-1]

			/*Crear el archivo o lanzar error*/
			err := Tools.CrearDisco(path)
			if err != nil {
				fmt.Println("ERROR MKdisk:: ", err)
				Mensaje = "ERROR MKdisk:: Ver Consola"
			}

			/*Arbir el archivo bin*/
			file, err := Tools.OpenFile(path)
			if err != nil {
				return "ERROR de MKDISK: No se pudo abrir el disco"
			}

			/*Crear el array del archivo de Ceros*/
			data := make([]byte, tamano)
			newErr := Tools.WriteObject(file, data, 0)
			if newErr != nil {
				fmt.Println("ERROR Mkdisk:: ", newErr)
				return "ERROR de MKDISK: Ver consola"
			}

			HoraActual := time.Now()
			Segs := HoraActual.Second()
			Mins := HoraActual.Minute()

			ActualHora := fmt.Sprintf("%02d%02d", Segs, Mins)
			idTmp, err := strconv.Atoi(ActualHora) /*Numero de ID temporal*/
			if err != nil {
				fmt.Println("ERROR Mkdisk: No se pudo convertir en entero la fecha en ID")
				Mensaje = "ERROR Mkdisk: No se pudo convertir en entero la fecha en ID"
			}

			/*Crear el objeto MBR*/
			var NuevoMBR Structs.MBR
			NuevoMBR.MbrSize = int32(tamano)
			NuevoMBR.Id = int32(idTmp)
			copy(NuevoMBR.Fit[:], fit)
			copy(NuevoMBR.FechaC[:], HoraActual.Format("02/01/2006 15:04"))
			/*Escribir el objeto en un archivo Bin*/
			if err := Tools.WriteObject(file, NuevoMBR, 0); err != nil {
				return "ERROR de MKDISK: Error al escribir el archivo Binario"
			}
			defer file.Close()

			fmt.Println("\n Se creo el disco", Disk, "Exitosamente!")

			/*Comprobar la informacion del MBR imprimiendolo*/
			var MBRtemp Structs.MBR
			if err := Tools.ReadObject(file, &MBRtemp, 0); err != nil {
				return "ERROR de MKDISK: No se pudo leer el disco"
			}
			Structs.ImprimirMBR(MBRtemp)

			fmt.Println("========================= FIN DEL COMANDO MKDISK ===================")
			Mensaje = "[========== Se creó el Disco: '" + Disk + "' Exitosamente! ==========]"

		} else {
			fmt.Println("ERROR MKdisk: El parametro, -size o -path no fue declarado!")
			Mensaje = "ERROR MKdisk: El parametro, -size o -path no fue declarado!"
		}
	}
	return Mensaje

}
