package main

//CORRER BACKEND: go run main.go
//CIRRER FRONTEND: npm run dev

import (
	S_ARCHIVO "MIA_2S2025_P1_201709035/Archives"
	COMANDO "MIA_2S2025_P1_201709035/Commands"
	U_COMANDO "MIA_2S2025_P1_201709035/Commands/Users"
	"MIA_2S2025_P1_201709035/Structs"
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/rs/cors"
)

type Entrada struct {
	Text string `json:"text"`
}

type StatusResponse struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

/*NUEVO MAIN PARA CONECTARLO CON EL FRONT*/
func main() {
	//El EndPoint
	http.HandleFunc("/analizar", CadenaAnalizar)

	c := cors.Default()

	handler := c.Handler(http.DefaultServeMux)

	//Inicializacion de la API
	fmt.Println("Servidor levantado en http://localhost:8080")
	http.ListenAndServe(":8080", handler)
}

func CadenaAnalizar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var status StatusResponse
	var RespuestaAnalizada string //Lo que se va a mandar ala funcion Analizar

	if r.Method == http.MethodPost { //COMPROBAR SI EL METODO ES POST!
		var cadena Entrada
		if err := json.NewDecoder(r.Body).Decode(&cadena); err != nil {
			http.Error(w, "Error al decodificar JSON", http.StatusBadRequest)
			status = StatusResponse{Message: "ERROR en lectura de Json", Type: "unsucces"}
			json.NewEncoder(w).Encode(status)
			return
		}

		read := bufio.NewScanner(strings.NewReader(cadena.Text))

		for read.Scan() {
			/*Manejar los saltos de linea*/
			if read.Text() != "" {
				/*Ignorar los comentarios*/
				line := strings.Split(read.Text(), "#")
				if len(line[0]) != 0 {
					fmt.Println("\n-------------------------------------------------------------")
					fmt.Println("Leyendo linea: ", line[0])
					RespuestaAnalizada += Analizar(line[0]) + "\n"
				}

				if len(line) > 1 && line[1] != "" {
					fmt.Println("Comentario detectado: " + line[1] + "\n")
				}
			}
		}

		w.WriteHeader(http.StatusOK)

		status = StatusResponse{Message: RespuestaAnalizada, Type: "succes"}
		json.NewEncoder(w).Encode(status)

	} else {
		status = StatusResponse{Message: "Metodo no permitido", Type: "unsucces"}
		json.NewEncoder(w).Encode(status)
	}
}

/*
	func main() {
		fmt.Println("!BIENVENIDO!")
		fmt.Println("Escriba un comando")
		read := bufio.NewScanner(os.Stdin)

		for {
			fmt.Println("$: ")
			read.Scan()

			entry := strings.TrimRight(read.Text(), " ") //Quita los espacios vacios
			line := strings.Split(entry, "#")            // Deteccion de los comentarios

			if strings.ToLower(line[0]) != "exit" {
				Analizar(line[0])
			} else {
				fmt.Println("SALIENDO...")
				break
			}
		}
		os.Exit(0)
	}
*/
func Analizar(ENTRADA string) string {
	//ANALIZAR CADA PARAMETRO INICIAL
	tmp := strings.TrimRight(ENTRADA, " ")
	Parametros := strings.Split(tmp, " -")
	Mensaje := ""

	//Administracion de los discos ***************************************************************************************************************************
	if strings.ToLower(Parametros[0]) == "mkdisk" { //					-- COMANDO DEL MKDISK --
		if len(Parametros) > 1 {
			Mensaje += COMANDO.Mkdisk(Parametros)
		} else {
			fmt.Println("ERROR de MKDISK: Faltan parametros!")
			Mensaje += "ERROR de MKDISK: Faltan parametros!"
		}

	} else if strings.ToLower(Parametros[0]) == "rmdisk" { //			-- COMANDO RMDISK --
		if len(Parametros) > 1 {
			if len(Parametros) > 2 {
				fmt.Println("ERROR de RMDISK: No se permite mas de un parametro!")
				Mensaje += "ERROR de RMDISK: No se permite mas de un parametro!"
			} else {
				Mensaje += COMANDO.Rmdisk(Parametros)
			}
		} else {
			fmt.Println("ERROR de RMDISK: Falta el parametro -path")
			Mensaje += "ERROR de RMDISK: Falta el parametro -path"
		}

	} else if strings.ToLower(Parametros[0]) == "fdisk" { //			-- COMANDO FDISK --
		if len(Parametros) > 1 {
			Mensaje += COMANDO.Fdisk(Parametros)
		} else {
			fmt.Println("ERROR de FDISK: Faltan parametros!")
			Mensaje += "ERROR de FDISK: Faltan parametros!"
		}

	} else if strings.ToLower(Parametros[0]) == "mount" { //			-- COMANDO MOUNT --
		if len(Parametros) > 1 {
			Mensaje += COMANDO.Mount(Parametros)
		} else {
			fmt.Println("ERROR de FDISK: Faltan parametros!")
			Mensaje += "ERROR de FDISK: Faltan parametros!"
		}

	} else if strings.ToLower(Parametros[0]) == "mounted" { // 			-- COMANDO MOUNTED --
		Mensaje += Structs.PrintMontadas()

	} else if strings.ToLower(Parametros[0]) == "rep" { // 				-- COMANDO REP --
		if len(Parametros) > 1 {
			COMANDO.Rep(Parametros)
		} else {
			fmt.Println("ERROR de REP: Faltan parametros!")
			Mensaje += "ERROR de REP: Faltan parametros!"
		}

		//Administracion de los discos ***************************************************************************************************************************
	} else if strings.ToLower(Parametros[0]) == "mkfs" { //				-- COMANDO MKFS ---
		if len(Parametros) > 1 {
			Mensaje += S_ARCHIVO.Mkfs(Parametros)
		} else {
			fmt.Println("ERROR de MKFS: Faltan parametros!")
			Mensaje += "ERROR de MKFS: Faltan parametros!"
		}

	} else if strings.ToLower(Parametros[0]) == "mkfile" { // 			-- COMANDO MKFILE --
		if len(Parametros) > 1 {
			//FUNCION MKFILE
		} else {
			fmt.Println("ERROR de MKFILE: Faltan parametros!")
			Mensaje += "ERROR de MKFILE: Faltan parametros!"
		}

	} else if strings.ToLower(Parametros[0]) == "mkdir" { // 			-- COMANDO MKDIR --
		if len(Parametros) > 1 {
			//FUNCION MKDIR
		} else {
			fmt.Println("ERROR de MKDIR: Faltan parametros!")
			Mensaje += "ERROR de MKDIR: Faltan parametros!"
		}

		//Administracion de Usuarios ******************************************************************************************************************************
	} else if strings.ToLower(Parametros[0]) == "login" { //			-- COMANDO LOGIN --
		if len(Parametros) > 1 {
			Mensaje += COMANDO.Login(Parametros)
		} else {
			fmt.Println("ERROR de LOGIN: Faltan parametros!")
			Mensaje += "ERROR de LOGIN: Faltan parametros!"
		}

	} else if strings.ToLower(Parametros[0]) == "logout" { //	 		-- COMANDO LOGOUT --
		if Structs.ActualUsuario.Status {
			Structs.ActualUsuario.Status = false
			Mensaje += "===== Sesión Cerrada ====="
		} else {
			Mensaje += "ERROR de LOGOUT: No hay sesión iniciada!"
		}

	} else if strings.ToLower(Parametros[0]) == "mkgrp" { // 			--COMANDO MKGRP --
		if len(Parametros) > 1 {
			if Structs.ActualUsuario.Status {
				if Structs.ActualUsuario.Nombre == "root" {
					Mensaje += U_COMANDO.Mkgrp(Parametros)
				} else {
					Mensaje += "ERROR solo 'root' puede usar este comando!"
				}
			} else {
				Mensaje += "ERROR no hay sesión iniciada!"
			}
		} else {
			fmt.Println("ERROR de MKGRP: Faltan parametros!")
			Mensaje += "ERROR de MKGRP: Faltan parametros!"
		}
		//crea un grupo, si el grupo existe ya, debe zampar error

	} else if strings.ToLower(Parametros[0]) == "rmgrp" { // 			--COMANDO RMGRP --
		if len(Parametros) > 1 {
			if Structs.ActualUsuario.Status {
				if Structs.ActualUsuario.Nombre == "root" {
					Mensaje += U_COMANDO.Rmgrp(Parametros)
				} else {
					Mensaje += "ERROR solo 'root' puede usar este comando!"
				}
			} else {
				Mensaje += "ERROR no hay sesión iniciada!"
			}
		} else {
			fmt.Println("ERROR de RMGRP: Faltan parametros!")
			Mensaje += "ERROR de RMGRP: Faltan parametros!"
		}
		//eliminar un grupo

	} else if strings.ToLower(Parametros[0]) == "mkusr" { // 			--COMANDO MKUSR --
		if len(Parametros) > 1 {
			if Structs.ActualUsuario.Status {
				if Structs.ActualUsuario.Nombre == "root" {
					Mensaje += U_COMANDO.Mkusr(Parametros)
				} else {
					Mensaje += "ERROR solo 'root' puede usar este comando!"
				}
			} else {
				Mensaje += "ERROR no hay sesión iniciada!"
			}
		} else {
			fmt.Println("ERROR de MKUSR: Faltan parametros!")
			Mensaje += "ERROR de MKUSR: Faltan parametros!"
		}
		//solo lo puede usar root
		//crea un usuario para la particion
	} else if strings.ToLower(Parametros[0]) == "rmusr" { // 			--COMANDO RMUSR --
		if len(Parametros) > 1 {
			if Structs.ActualUsuario.Status {
				if Structs.ActualUsuario.Nombre == "root" {
					Mensaje += U_COMANDO.Rmusr(Parametros)
				} else {
					Mensaje += "ERROR solo 'root' puede usar este comando!"
				}
			} else {
				Mensaje += "ERROR no hay sesión iniciada!"
			}
		} else {
			fmt.Println("ERROR de RMUSR: Faltan parametros!")
			Mensaje += "ERROR de RMUSR: Faltan parametros!"
		}
		//elimina un usuario de la particion
		//solo root lo usara
	} else if strings.ToLower(Parametros[0]) == "chgrp" { // 			--COMANDO CHGRP --
		if len(Parametros) > 1 {
			if Structs.ActualUsuario.Status {
				if Structs.ActualUsuario.Nombre == "root" {
					Mensaje += U_COMANDO.Chgrp(Parametros)
				} else {
					Mensaje += "ERROR solo 'root' puede usar este comando!"
				}
			} else {
				Mensaje += "ERROR no hay sesión iniciada!"
			}
		} else {
			fmt.Println("ERROR de CHGRP: Faltan parametros!")
			Mensaje += "ERROR de CHGRP: Faltan parametros!"
		}
		//cambia de grupo al usuario
		//solo lo puede usar root
	} else {
		fmt.Println("ERROR: Comando no reconocible!")
		Mensaje += "ERROR: Comando no reconocible!"
	}

	return Mensaje
}
