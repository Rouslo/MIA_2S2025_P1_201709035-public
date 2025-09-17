package Structs

import (
	"MIA_2S2025_P1_201709035/Tools"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

/*SuperBloque*/
type Superblock struct {
	S_filesystem_type   int32
	S_inodes_count      int32
	S_blocks_count      int32
	S_free_blocks_count int32
	S_free_inodes_count int32
	S_mtime             [16]byte
	S_umtime            [16]byte
	S_mnt_count         int32
	S_magic             int32
	S_inode_size        int32
	S_block_size        int32
	S_first_ino         int32
	S_first_blo         int32
	S_bm_inode_start    int32
	S_bm_block_start    int32
	S_inode_start       int32
	S_block_start       int32
}

/*Inodo*/
type Inode struct {
	I_uid   int32
	I_gid   int32
	I_size  int32
	I_atime [16]byte
	I_ctime [16]byte
	I_mtime [16]byte
	I_block [15]int32
	I_type  [1]byte
	I_perm  [3]byte
}

/*Bloque de carpetas*/
type FolderBlock struct {
	B_content [4]Content
}

type Content struct {
	B_name  [12]byte
	B_inodo int32
}

/*Funcion que anula los bytes nulos para B_name*/
func get_B_name(name string) string {
	nullPosition := strings.IndexByte(name, 0)

	if nullPosition != -1 {
		if nullPosition != 0 {
			name = name[:nullPosition]
		} else {
			name = "-"
		}
	}
	return name /*Al retonarnar -1 quiere decir que no tiene bytes nulos*/
}

/*Bloque de Archivos*/
type FileBlock struct {
	B_content [64]byte
}

/*Anulacion de bytes para B_content para mostrar rreporte*/
func get_B_content(name string) string {
	name = strings.ReplaceAll(name, "\n", "<br/>")
	nullPosition := strings.IndexByte(name, 0)

	if nullPosition != -1 {
		if nullPosition != 0 {
			name = name[:nullPosition]
		} else {
			name = "-"
		}
	}
	return name
}

/*Bloque de apuntadores indirectos*/
type Pointerblock struct {
	B_pointers [16]int32
}

type Bite struct {
	Val [1]byte
}

// EXT3 -----------------------------------------------------------------------------------------
type Journaling struct {
	Size      int32
	Ultimo    int32
	Contenido [50]Content_J
}

type Content_J struct {
	Operation [10]byte
	Path      [100]byte
	Content   [100]byte
	Date      [16]byte
}

func GetOperation(nombre string) string {
	posicionNulo := strings.IndexByte(nombre, 0)
	nombre = nombre[:posicionNulo]
	return nombre
}

func GetPath(nombre string) string {
	posicionNulo := strings.IndexByte(nombre, 0)
	nombre = nombre[:posicionNulo]
	return nombre
}

func GetContent(nombre string) string {
	posicionNulo := strings.IndexByte(nombre, 0)
	nombre = nombre[:posicionNulo]
	return nombre
}

//*----------------------------------------------------------------------------------------------------------

func RepSB(particion Partition, disco *os.File) string {
	cad := ""
	var SuperBloque Superblock
	//para las logicas el superbloque se escribe/lee en particion.start+binary.size(structs.EBR)
	err := Tools.ReadObject(disco, &SuperBloque, int64(particion.Start))
	if err != nil {
		fmt.Println("REP Error. Particion sin formato")
		return cad
	}
	//ESCRIBIR EL REPORTE
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_filesystem_type </td> \n  <td bgcolor='#faff6e'> EXT%d </td> \n </tr> \n", SuperBloque.S_filesystem_type)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_inodes_count </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", SuperBloque.S_inodes_count)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_blocks_count </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", SuperBloque.S_blocks_count)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_free_inodes_count </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", SuperBloque.S_free_inodes_count)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_free_blocks_count </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", SuperBloque.S_free_blocks_count)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_mtime </td> \n  <td bgcolor='#7FC97F'> %s </td> \n </tr> \n", string(SuperBloque.S_mtime[:]))
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_umtime </td> \n  <td bgcolor='#faff6e'> %s </td> \n </tr> \n", string(SuperBloque.S_mtime[:]))
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_mnt_count </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", SuperBloque.S_mnt_count)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_magic </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", SuperBloque.S_magic)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_inode_size </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", SuperBloque.S_inode_size)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_block_size </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", SuperBloque.S_block_size)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_first_ino </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", SuperBloque.S_first_ino)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_first_blo </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", SuperBloque.S_first_blo)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_bm_inode_start </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", SuperBloque.S_bm_inode_start)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_bm_block_start </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", SuperBloque.S_bm_block_start)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_inode_start </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", SuperBloque.S_inode_start)
	cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#faff6e'> S_block_start </td> \n  <td bgcolor='#faff6e'> %d </td> \n </tr> \n", SuperBloque.S_block_start)
	if SuperBloque.S_filesystem_type == 3 {
		var journal Journaling
		Tools.ReadObject(disco, &journal, int64(particion.Start+int32(binary.Size(Superblock{}))))
		cad += fmt.Sprintf(" <tr>\n  <td bgcolor='#7FC97F'> S_journaling_size </td> \n  <td bgcolor='#7FC97F'> %d </td> \n </tr> \n", journal.Size)
	}
	return cad
}
