package Commands

import (
	"fmt"
	"os"
	"strings"
)

func Rmdisk(PARAMETROS []string) string {
	fmt.Println("========================= Se Detecto un comando RMDISK =========================")

	Parametro := strings.Split(PARAMETROS[1], "=") /*Splitear el comando en [path Ruta]*/
	Ruta := Parametro[1]                           /*Capturamos la ruta aqui*/
	Mensaje := ""

	if Parametro[0] == "path" { /*verificar si el parametro es justamente path*/
		err := os.Remove(Ruta)
		if err != nil {
			fmt.Println("ERROR RMdisk:", err)
			Mensaje = "ERROR de RMDISK: No existe el Disco especificado!"
		} else {
			fmt.Println("Disco Eliminado con éxito!")
			Mensaje = "[====== Disco en ruta: " + Ruta + " Eliminado con éxito! ======]"
			fmt.Println("========================= Fin del comando RMDISK =========================")
		}

	} else {
		fmt.Println("ERROR de RMDISK: El parametro, -path no fue declarado!")
		Mensaje = "ERROR de RMDISK: El parametro, -path no fue declarado!"
	}
	return Mensaje
}
