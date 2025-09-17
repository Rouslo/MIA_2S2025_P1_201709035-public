package Structs

import (
	"MIA_2S2025_P1_201709035/Tools"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

type MBR struct {
	MbrSize    int32
	FechaC     [16]byte
	Id         int32
	Fit        [1]byte
	Partitions [4]Partition
}

type Partition struct {
	Status      [1]byte
	Type        [1]byte
	Fit         [1]byte
	Start       int32
	Size        int32
	Name        [16]byte
	Correlative int32
	Id          [4]byte
}

// Colocar valores de las paticiones
func (p *Partition) SetInfo(newType string, fit string, newStart int32, newSize int32, name string, correlative int32) {
	p.Size = newSize
	p.Start = newStart
	p.Correlative = correlative
	copy(p.Name[:], name)
	copy(p.Fit[:], fit)
	copy(p.Status[:], "I")
	copy(p.Type[:], newType)
}

// Imprimir reporte de struct
func ImprimirMBR(data MBR) {
	fmt.Println("\n      Disco")
	fmt.Printf("CreationDate: %s, fit: %s, size: %d, id: %d\n", string(data.FechaC[:]), string(data.Fit[:]), data.MbrSize, data.Id)
	for i := 0; i < 4; i++ {
		fmt.Printf("Partition %d: %s, %s, %d, %d, %s, %d\n", i,
			string(data.Partitions[i].Name[:]), string(data.Partitions[i].Type[:]), data.Partitions[i].Start,
			data.Partitions[i].Size, string(data.Partitions[i].Fit[:]), data.Partitions[i].Correlative)
	}
}

// Métodos para la partición
func GetName(nombre string) string {
	posNulo := strings.IndexByte(nombre, 0)

	if posNulo != -1 {
		/*Guarda cadena hasta que sea nulo*/
		nombre = nombre[:posNulo]
	}
	return nombre
}

func GetId(Id string) string {
	posNulo := strings.IndexByte(Id, 0)

	if posNulo != -1 {
		Id = "-"
	}
	return Id
}

func (p *Partition) GetEnd() int32 {
	return p.Start + p.Size
}

type EBR struct {
	Status [1]byte
	Type   [1]byte
	Fit    [1]byte
	Start  int32
	Size   int32
	Name   [16]byte
	Next   int32
}

func (e *EBR) SetInfo(fit string, newStart int32, newSize int32, name string, newNext int32) {
	e.Size = newSize
	e.Start = newStart
	e.Next = newNext
	copy(e.Name[:], name)
	copy(e.Fit[:], fit)
	copy(e.Status[:], "I") /*Inactivo*/
	copy(e.Type[:], "L")
}

func (e *EBR) GetEnd() int32 {
	return e.Start + e.Size + int32(binary.Size(e))
}

func GetInMount(data Mount) string {
	return data.MPath
}

func PrintMBR(data MBR) {
	fmt.Println("\n     Disco")
	fmt.Printf("CreationDate: %s, fit: %s, size: %d, id: %d\n", string(data.FechaC[:]), string(data.Fit[:]), data.MbrSize, data.Id)
	for i := 0; i < 4; i++ {
		fmt.Printf("Partition %d: %s, %s, %d, %d, %s, %d\n", i, string(data.Partitions[i].Name[:]), string(data.Partitions[i].Type[:]),
			data.Partitions[i].Start, data.Partitions[i].Size, string(data.Partitions[i].Fit[:]), data.Partitions[i].Correlative)
	}
}

func PrintEBR(data EBR) {
	fmt.Println("Estado_Particion: ", string(data.Status[:]))
	fmt.Println("Tipo_Particion: ", string(data.Type[:]))
	fmt.Println("Ajuste_Particion: ", string(data.Fit[:]))
	fmt.Println("Inicio_Particion: ", data.Start)
	fmt.Println("Tamaño_Particion: ", data.Size)
	fmt.Println("Nombre_Particion: ", string(data.Name[:]))
	fmt.Println("Siguiente_Particion: ", data.Next)
}

func RepGraphviz(data MBR, disco *os.File) string {
	disponible := int32(0)
	contenido := ""
	inicioLibre := int32(binary.Size(data))
	for i := 0; i < 4; i++ {
		if data.Partitions[i].Size > 0 {

			disponible = data.Partitions[i].Start - inicioLibre
			inicioLibre = data.Partitions[i].Start + data.Partitions[i].Size

			if disponible > 0 {
				contenido += fmt.Sprintf(" <tr>\n <td bgcolor='#808080' COLSPAN=\"2\"> ESPACIO LIBRE <br/> %d bytes </td> \n </tr> \n", disponible)
			}
			/*Contenido de la particion*/
			contenido += " <tr>\n  <td bgcolor='DeepSkyBlue' COLSPAN=\"2\"> PARTICION </td> \n </tr> \n"
			contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='Azure'> part_status </td> \n  <td bgcolor='Azure'> %s </td> \n </tr> \n", string(data.Partitions[i].Status[:]))
			contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='LightSkyBlue'> part_type </td> \n  <td bgcolor='LightSkyBlue'> %s </td> \n </tr> \n", string(data.Partitions[i].Type[:]))
			contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='Azure'> part_fit </td> \n  <td bgcolor='Azure'> %s </td> \n </tr> \n", string(data.Partitions[i].Fit[:]))
			contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='LightSkyBlue'> part_start </td> \n  <td bgcolor='LightSkyBlue'> %d </td> \n </tr> \n", data.Partitions[i].Start)
			contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='Azure'> part_size </td> \n  <td bgcolor='Azure'> %d </td> \n </tr> \n", data.Partitions[i].Size)
			contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='LightSkyBlue'> part_name </td> \n  <td bgcolor='LightSkyBlue'> %s </td> \n </tr> \n", GetName(string(data.Partitions[i].Name[:])))
			contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='Azure'> part_id </td> \n  <td bgcolor='Azure'> %s </td> \n </tr> \n", GetId(string(data.Partitions[i].Id[:])))
			if string(data.Partitions[i].Type[:]) == "E" {
				contenido += repLogicas(data.Partitions[i], disco)
			}
		}
	}

	disponible = data.MbrSize - inicioLibre
	if disponible > 0 {
		contenido += fmt.Sprintf(" <tr>\n <td bgcolor='#808080' COLSPAN=\"2\"> ESPACIO LIBRE <br/> %d bytes </td> \n </tr> \n", disponible)
	}

	return contenido
}

func repLogicas(particion Partition, disco *os.File) string {
	contenido := ""

	var actual EBR
	if err := Tools.ReadObject(disco, &actual, int64(particion.Start)); err != nil {
		fmt.Println("Rep Error: No se encontró EBR para reportar lógicas")
		return ""
	}

	//Primera lógica
	if actual.Size != 0 {
		contenido += " <tr>\n  <td bgcolor='SteelBlue' COLSPAN=\"2\"> PARTICION LOGICA </td> \n </tr> \n"
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#afff6e'> part_status </td> \n  <td bgcolor='#afff6e'> %s </td> \n </tr> \n", string(actual.Status[:]))
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='SkyBlue'> part_next </td> \n  <td bgcolor='SkyBlue'> %d </td> \n </tr> \n", actual.Next)
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#afff6e'> part_fit </td> \n  <td bgcolor='#afff6e'> %s </td> \n </tr> \n", string(actual.Fit[:]))
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='SkyBlue'> part_start </td> \n  <td bgcolor='SkyBlue'> %d </td> \n </tr> \n", actual.Start)
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#afff6e'> part_size </td> \n  <td bgcolor='#afff6e'> %d </td> \n </tr> \n", actual.Size)
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='SkyBlue'> part_name </td> \n  <td bgcolor='SkyBlue'> %s </td> \n </tr> \n", GetName(string(actual.Name[:])))
	}

	//Resto de lógicas
	for actual.Next != -1 {
		if err := Tools.ReadObject(disco, &actual, int64(actual.Next)); err != nil {
			fmt.Println("ERROR De REP: No fue posible leer  las particiones logicas")
			return ""
		}
		contenido += " <tr>\n  <td bgcolor='SteelBlue' COLSPAN=\"2\"> PARTICION LOGICA </td> \n </tr> \n"
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#afff6e'> part_status </td> \n  <td bgcolor='#afff6e'> %s </td> \n </tr> \n", string(actual.Status[:]))
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='SkyBlue'> part_next </td> \n  <td bgcolor='SkyBlue'> %d </td> \n </tr> \n", actual.Next)
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#afff6e'> part_fit </td> \n  <td bgcolor='#afff6e'> %s </td> \n </tr> \n", string(actual.Fit[:]))
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='SkyBlue'> part_start </td> \n  <td bgcolor='SkyBlue'> %d </td> \n </tr> \n", actual.Start)
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='#afff6e'> part_size </td> \n  <td bgcolor='#afff6e'> %d </td> \n </tr> \n", actual.Size)
		contenido += fmt.Sprintf(" <tr>\n  <td bgcolor='SkyBlue'> part_name </td> \n  <td bgcolor='SkyBlue'> %s </td> \n </tr> \n", GetName(string(actual.Name[:])))
	}
	return contenido
}
