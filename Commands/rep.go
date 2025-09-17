package Commands

import (
	"MIA_2S2025_P1_201709035/Structs"
	"MIA_2S2025_P1_201709035/Tools"
	"fmt"
	"path/filepath"
	"strings"
)

func Rep(PARAMETROS []string) {
	fmt.Println("======================== SE DETECTO COMANDO REP =============================")
	var name string
	var path string
	var ide string
	parametrosCorrectos := true

	for _, parametro := range PARAMETROS[1:] { /*Comprobar errores en parametros*/
		tmp2 := strings.TrimRight(parametro, " ")
		tmp := strings.Split(tmp2, "=")

		if len(tmp) != 2 {
			fmt.Println("ERROR de REP: No se reconocio el parametro ", tmp[0])
			parametrosCorrectos = false
			break
		}

		if strings.ToLower(tmp[0]) == "name" {
			name = strings.ToLower(tmp[1])
		} else if strings.ToLower(tmp[0]) == "path" {
			name = strings.ReplaceAll(tmp[1], "\"", "")
			path = name
		} else if strings.ToLower(tmp[0]) == "id" {
			ide = strings.ToUpper(tmp[1])
		} else {
			fmt.Println("ERROR de REP: Parametro NO valido", tmp[0])
			parametrosCorrectos = false
			break
		}
	}

	if parametrosCorrectos {
		if name != "" && ide != "" && path != "" {
			switch name {
			case "mbr":
				mbr(path, ide)
			case "disk":
				fmt.Println("------REPORTE DE DISK------")
			case "inode":
				fmt.Println("------REPORTE DE INODE------")
			case "block":
				fmt.Println("------REPORTE DE BLOCK------")
			case "bm_inode":
				fmt.Println("------REPORTE DE BM_INODE------")
			case "bm_block":
				fmt.Println("------REPORTE DE BM_BLOCK------")
			case "tree":
				fmt.Println("------REPORTE DE TREE------")
			case "sb":
				//Structs.RepSB(ide, path) PASARLE EL OBJETO DE PARTICION Y EL OBJETO DEL DISCO QUIERE DECIR QUE HAY QUE CARGARLOS ANTES AQUI
			case "file":
				fmt.Println("------REPORTE DE FILE------")
			case "ls":
				fmt.Println("------REPORTE DE LS------")
			default:
				fmt.Println("ERROR de REP: No se reconoce el repoorte en -name")
			}
		} else {
			fmt.Println("ERROR de REP: Faltan parametros!")
		}
	}
}

func mbr(path string, id string) {
	var pathDico string
	existe := false

	for _, montado := range Structs.DiscosMontados {
		if montado.Id == id {
			pathDico = montado.Path
			existe = true
			break
		}
	}

	if existe {
		tmp := strings.Split(path, "/") /* /dir1/dir2/reporte */
		nombreReporte := strings.Split(tmp[len(tmp)-1], ".")[0]

		/*BUSCAR EL DISCO QUE SE QUIERE HACER EL REPORTE*/
		tmp = strings.Split(pathDico, "/")
		disco := strings.Split(tmp[len(tmp)-1], ".")[0]

		file, err := Tools.OpenFile(pathDico)
		if err != nil {
			return
		}

		var mbr Structs.MBR
		if err := Tools.ReadObject(file, &mbr, 0); err != nil {
			return
		}

		defer file.Close()

		//REPORTE DE GRAPHVIZ
		contenido := "digraph { \nnode [ shape=none ] \nTablaReportNodo [ label = < <table border=\"1\"> \n"
		contenido += " <tr>\n  <td bgcolor='SlateBlue' COLSPAN=\"2\"> Reporte De MBR </td> \n </tr> \n"
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#afff6e'> mbr_tamano </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", mbr.MbrSize)
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#AFA1D1'> mbr_fecha_creacion </td> \n  <td bgcolor='#AFA1D1'> %s </td> \n </tr> \n", string(mbr.FechaC[:]))
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> mbr_disk_signature </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr>  \n", mbr.Id)
		contenido += Structs.RepGraphviz(mbr, file)
		contenido += "</table> > ]\n}"

		carpeta := filepath.Dir(path)
		rutaReporte := "." + carpeta + "/" + nombreReporte + ".dot"

		Tools.RepGraphizMBR(rutaReporte, contenido, nombreReporte)
		fmt.Println(" Reporte MBR del disco " + disco + " creado exitosamente")
	} else {
		fmt.Println("REP Error: Id de MBR No existe")
	}
}
