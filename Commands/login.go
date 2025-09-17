package Commands

import (
	"MIA_2S2025_P1_201709035/Structs"
	"MIA_2S2025_P1_201709035/Tools"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
)

func Login(PARAMETROS []string) string {
	fmt.Println("=========== SE DETECTO EL COMANDO LOGIN ================")
	var user string
	var pass string
	var id string
	var pathDisco string
	parametrosCorrectos := true
	Mensaje := ""

	/*Comprobar si no hay otro usuario logueado*/
	if Structs.ActualUsuario.Status { //False: No hay sesion, True: Si hay sesion
		fmt.Println("ERROR de LOGIN: Ya hay una sesión iniciada!")
		return "ERROR de LOGIN: Ya hay una sesión iniciada!"
	}

	for _, parametro := range PARAMETROS[1:] {
		tmp2 := strings.TrimRight(parametro, " ")
		tmp := strings.Split(tmp2, "=")

		/*Si el primer parametro viene sin valor*/
		if len(tmp) != 2 {
			fmt.Println("ERROR de LOGIN: El valor del parametro no se reconoce: ", tmp[0])
			Mensaje = "ERROR de LOGIN: El valor del parametro no se reconoce: " + tmp[0]
			break
		}

		/*Validar los parametros*/
		if strings.ToLower(tmp[0]) == "id" {
			id = strings.ToUpper(tmp[1])

		} else if strings.ToLower(tmp[0]) == "user" {
			user = tmp[1]

		} else if strings.ToLower(tmp[0]) == "pass" {
			pass = tmp[1]

		} else {
			fmt.Println("ERROR de LOGIN: El parametro es desconocido: ", tmp[0])
			Mensaje = "ERROR de LOGIN: El parametro es desconocido: " + tmp[0]
			parametrosCorrectos = false
			break
		}
	}

	if id != "" {
		/*Buscar en las particiones montadas el struct de particiones*/
		for _, montada := range Structs.DiscosMontados {
			if montada.Id == id {
				pathDisco = montada.Path
			}
		}
		if pathDisco == "" {
			fmt.Print("ERROR DE LOGIN: La id proporcionada no existe")
			Mensaje = "ERROR DE LOGIN: La id proporcionada no existe"
			parametrosCorrectos = false
		}
	} else {
		fmt.Println("ERROR DE LOGIN: No se declaro una ID")
		Mensaje = "ERROR DE LOGIN: No se declaro una ID"
		parametrosCorrectos = false
	}

	if parametrosCorrectos {
		if user != "" && pass != "" {
			/*Recorrer disco donde contega esa ID*/
			disco, err := Tools.OpenFile(pathDisco)
			if err != nil {
				return "ERROR de LOGIN: No se encontro un disco con la ID"
			}

			/*Cargando el MBR*/
			var mbr Structs.MBR
			if err := Tools.ReadObject(disco, &mbr, 0); err != nil {
				return "ERROR de LOGIN: No se pudo cargar el MBR"
			}
			defer disco.Close()

			/*Verificar que el ID exista*/
			indice := -1
			for i := 0; i < 4; i++ {
				identificador := Structs.GetId(string(mbr.Partitions[i].Id[:]))
				if identificador == id {
					indice = i /*1*/
					break
				}
			}

			var superBlock Structs.Superblock /*Cargar el superbloque*/
			errSB := Tools.ReadObject(disco, &superBlock, int64(mbr.Partitions[indice].Start))
			if errSB != nil {
				fmt.Println("ERROR de LOGIN: Particion sin formato")
				return "ERROR de LOGIN: Particion sin formato"
			}

			var inodo Structs.Inode /*Buscar el user en el inode 1*/
			Tools.ReadObject(disco, &inodo, int64(superBlock.S_inode_start+int32(binary.Size(Structs.Inode{}))))

			//Leer datos del users.txt
			var contenido string
			var fileBlock Structs.FileBlock
			for _, item := range inodo.I_block {
				if item != -1 {
					Tools.ReadObject(disco, &fileBlock, int64(superBlock.S_block_start+(item*int32(binary.Size(Structs.FileBlock{})))))
					contenido += string(fileBlock.B_content[:])
				}
			}

			linea := strings.Split(contenido, "\n")
			/*UID, TIPO, GRUPO, USUARIO, CONTRASEÑA*/

			isLoginAlready := true //Para saber si ya esta logueado
			for _, reg := range linea {
				usuario := strings.Split(reg, ",")

				if len(usuario) == 5 {
					/*Ver si esta aun existente*/
					if usuario[0] != "0" {
						if usuario[3] == user {
							if usuario[4] == pass {
								isLoginAlready = false
								Structs.ActualUsuario.Id = id
								buscarGrupoID(linea, usuario[2])
								IDdeUsuario(usuario[0])
								Structs.ActualUsuario.Nombre = user
								Structs.ActualUsuario.Status = true
								Structs.ActualUsuario.PathD = pathDisco
								fmt.Println("Se incio sesion correctamente!")
								Mensaje = " ===== Bienvenido " + user + " ====="
							} else {
								isLoginAlready = false
								fmt.Println("ERROR de Login: Contraseña Incorrecta!")
								Mensaje = "ERROR de Login: Contraseña Incorrecta!"
							}
							break
						}
					}
				}
			}

			if isLoginAlready {
				fmt.Println("ERROR de LOGIN: No existe el usuario!")
				Mensaje = "ERROR de LOGIN: No existe el usuario!"
			}

		} else {
			fmt.Println("ERROR de LOGIN: No se especificó el usuario o la contraseña!")
			Mensaje = "ERROR de LOGIN: No se especificó el usuario o la contraseña!"
		}
	}
	return Mensaje
}

func buscarGrupoID(lineaID []string, group string) {
	for _, registro := range lineaID[:len(lineaID)-1] {
		datos := strings.Split(registro, ",")
		if len(datos) == 3 {
			if datos[2] == group {
				/*Convertir al numero*/
				id, errId := strconv.Atoi(datos[0])
				if errId != nil {
					fmt.Println("ERROR de LOGIN: Hubo un error en el Id del grupo")
					return
				}
				Structs.ActualUsuario.IdGrp = int32(id)
				return
			}
		}
	}
}

func IDdeUsuario(id string) {
	idU, errId := strconv.Atoi(id)
	if errId != nil {
		fmt.Println("ERROR de LOGIN: Hubo un error en el Id del usuario")
		return
	}
	Structs.ActualUsuario.IdUsr = int32(idU)
}
