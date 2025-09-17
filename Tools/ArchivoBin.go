package Tools

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func CrearDisco(path string) error {
	//Comprobar si el disco ya existe
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		fmt.Println("ERROR al crear el Disco en el PATH: ", err)
		return err
	}
	//Si no existe, crearlo
	if _, err := os.Stat(path); os.IsNotExist(err) {
		newFile, err := os.Create(path)
		if err != nil {
			fmt.Println("ERROR al crear el Disco: ", path)
			return err
		}
		defer newFile.Close()
	}
	return nil
}

func OpenFile(nombre string) (*os.File, error) {
	file, err := os.OpenFile(nombre, os.O_RDWR, 0644)
	if err != nil {
		fmt.Println("ERROR al abrir el archivo: ", err)
		return nil, err
	}
	return file, nil
}

// FUNCION QUE ESCRIBE UN AOBJETO EN UN ARCHIVO BIN
func WriteObject(file *os.File, data interface{}, position int64) error {
	file.Seek(position, 0) /*La position determina que byte va a agarrar primero, sirve para crear las particiones*/
	err := binary.Write(file, binary.LittleEndian, data)
	if err != nil {
		fmt.Println("Err WriteObject==", err)
		return err
	}
	return nil
}

// FUNCION QUE LEE EL ARCHIVO BIN
func ReadObject(file *os.File, data interface{}, position int64) error {
	file.Seek(position, 0)
	err := binary.Read(file, binary.LittleEndian, data)
	if err != nil {
		fmt.Println("Err ReadObject==", err)
		return err
	}
	return nil
}

// FUNCION PARA ELIMINAR UNA PARTICION LOGICA
func DeletePartL(size int32) []byte {
	datos := make([]byte, size)
	return datos
}

// PRUEBA LA ESCRITURA DE LA PARTICION LOGICA
func EscribirPartL(size int32) string {
	cad := strings.Repeat("L", int(size))
	return cad
}

// func graphviz -*-*-*-*-*-*-*
func RepGraphizMBR(path string, contenido string, nombre string) error {
	//asegurar la ruta
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		fmt.Println("Error al crear el reporte, path: ", err)
		return err
	}
	// Abrir o crear un archivo para escritura
	file, err := os.Create(path)
	if err != nil {
		fmt.Println("Error al crear el archivo:", err)
		return err
	}
	defer file.Close()

	// Escribir en el archivo
	_, err = file.WriteString(contenido)
	if err != nil {
		fmt.Println("Error al escribir en el archivo:", err)
		return err
	}

	rep2 := dir + "/" + nombre + ".png"
	cmd := exec.Command("dot", "-Tpng", path, "-o", rep2)
	err = cmd.Run()
	if err != nil {
		log.Fatalf("Error al generar el reporte PNG: %v", err)
	}

	return err
}
