package Archives

import (
	"MIA_2S2025_P1_201709035/Structs"
	"MIA_2S2025_P1_201709035/Tools"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"
)

func Mkfs(entrada []string) string {
	fmt.Println("===================== SE DECTECTO COMANDO MKFS ========================")
	var id string
	parametrosCorrectos := true
	var DiskPath string
	Mensaje := ""

	for _, parametro := range entrada[1:] {
		tmp := strings.TrimRight(parametro, " ")
		values := strings.Split(tmp, "=")

		if len(values) != 2 {
			fmt.Println("ERROR de MKFS: El valor del parametro es incorrecto!")
			Mensaje = "ERROR de MKFS: El valor del parametro es incorrecto!"
			break
		}

		if strings.ToLower(values[0]) == "id" {
			id = strings.ToUpper(values[1])
		} else if strings.ToLower(values[0]) == "type" {
			if strings.ToLower(values[1]) != "full" {
				fmt.Println("ERROR de MKFS: valor en -type no se reconoce!")
				Mensaje = "ERROR de MKFS: valor en -type no se reconoce!"
				parametrosCorrectos = false
				break
			}
		} else {
			fmt.Println("ERROR de MKFS: No se puede reconocer el parametro!")
			Mensaje = "ERROR de MKFS: No se puede reconocer el parametro!"
			parametrosCorrectos = false
			break
		}
	}

	/*Obtenemos la particion que corresponda con la ID*/
	if id != "" {

		for _, montado := range Structs.DiscosMontados { //89845564613
			if montado.Id == id {
				DiskPath = montado.Path
			}
		}
		if DiskPath == "" {
			fmt.Println("ERROR de MKFS: La id ingresada no existe!")
			Mensaje = "ERROR de MKFS: La id ingresada no existe!"
			parametrosCorrectos = false
		}
	} else {
		fmt.Println("ERROR de MKFS: No se ingreso alguna ID")
		Mensaje = "ERROR de MKFS: No se ingreso alguna ID"
		parametrosCorrectos = false
	}

	if parametrosCorrectos {
		/*Se abre la particion del disco*/
		disk, err := Tools.OpenFile(DiskPath)
		if err != nil {
			return "ERROR de MKFS: No se pudo abrir la particion del disco"
		}

		/*cargamos el MBR*/
		var mbr Structs.MBR
		if err := Tools.ReadObject(disk, &mbr, 0); err != nil {
			return "ERROR de MKFS: No se pudo cargar el MBR del disco"
		}
		defer disk.Close()

		/*Buscamos la particion de la ID*/
		eliminate := true

		for i := 0; i < 4; i++ {
			identF := Structs.GetId(string(mbr.Partitions[i].Id[:]))
			fmt.Println(identF, " ", id)
			if identF == id {
				eliminate = false /*Se cancela al encontrar la particion*/

				/*Crear el super bloque con los datos*/
				var NuevoSuperBlock Structs.Superblock
				Tools.ReadObject(disk, &NuevoSuperBlock, int64(mbr.Partitions[i].Start))

				/*tamaños fisicos: SuperBlock = 92, Inodo = 124, Block = 64*/
				Numerador := int(mbr.Partitions[i].Size) - binary.Size(Structs.Superblock{})
				Denominador := 4 + binary.Size(Structs.Inode{}) + 3*binary.Size(Structs.FileBlock{})
				n := int32(Numerador / Denominador) /*Este es el numero de Inodos*/

				/*Inicializacion de atributos del superbloque*/
				NuevoSuperBlock.S_blocks_count = int32(3 * n)
				NuevoSuperBlock.S_free_blocks_count = int32(3 * n)

				NuevoSuperBlock.S_inodes_count = n      /*Total de inodos que se crean*/
				NuevoSuperBlock.S_free_inodes_count = n /*Inodos libres -TODOS AL CREARLO-*/

				NuevoSuperBlock.S_inode_size = int32(binary.Size(Structs.Inode{}))
				NuevoSuperBlock.S_block_size = int32(binary.Size(Structs.FileBlock{}))

				now := time.Now()
				copy(NuevoSuperBlock.S_mtime[:], now.Format("02/01/2006 15:04"))
				/*Si la fecha del desmontaje coincide con el monte, es debido a que aun no se monta*/
				copy(NuevoSuperBlock.S_umtime[:], now.Format("02/01/2006 15:04"))
				NuevoSuperBlock.S_mnt_count += 1 /*Se monta por primera vez*/
				NuevoSuperBlock.S_magic = 0xEF53

				EXT2Creation(n, mbr.Partitions[i], NuevoSuperBlock, now.Format("02/01/2006 15:04"), disk)

				fmt.Println("La particion con la ID: ", id, "Se formateó")
				Mensaje = "LA particion con la ID: '" + id + "' se formateó Correctamente!"
				fmt.Println("===================== FIN DE COMANDO MKFS ========================")
				break
			}
		}

		if eliminate {
			fmt.Println("ERROR de MKFS: No se pudo formatear la particion con el ID proporcionado")
			Mensaje = "ERROR de MKFS: No se pudo formatear la particion con el ID proporcionado"
		}
	}
	return Mensaje
}

func EXT2Creation(n int32, particion Structs.Partition, NuevoSuperBloque Structs.Superblock, date string, disk *os.File) {

	/*Tipo de archivo*/
	NuevoSuperBloque.S_filesystem_type = 2 /*EXT2 o EXT3*/
	/*Bitmap de Inodos*/
	NuevoSuperBloque.S_bm_inode_start = particion.Start + int32(binary.Size(Structs.Superblock{}))
	/*Bitmap de bloques*/
	NuevoSuperBloque.S_bm_block_start = NuevoSuperBloque.S_bm_inode_start + n
	/*Creacion del primer Inodo*/
	NuevoSuperBloque.S_inode_start = NuevoSuperBloque.S_bm_block_start + 3*n
	/*Creacion del primer bloque*/
	NuevoSuperBloque.S_block_start = NuevoSuperBloque.S_inode_start + n*int32(binary.Size(Structs.Inode{}))

	/*Se resta 2 blocks y dos inodes para ocupar unlugar para la carpeta raiz y el txt de usuario*/
	NuevoSuperBloque.S_free_inodes_count -= 2
	NuevoSuperBloque.S_free_blocks_count -= 2

	/*El primer Inodo LIbre*/
	NuevoSuperBloque.S_first_ino = int32(2)
	/*Primer bloque libre*/
	NuevoSuperBloque.S_first_blo = int32(2)

	/*Limpiar el espacio del bitmap de inodos*/
	InodoData := make([]byte, n)
	InodoErr := Tools.WriteObject(disk, InodoData, int64(NuevoSuperBloque.S_bm_inode_start))
	if InodoErr != nil {
		fmt.Println("ERROR de MKFS: ", InodoErr)
		return
	}

	BlockData := make([]byte, 3*n)
	BlockErr := Tools.WriteObject(disk, BlockData, int64(NuevoSuperBloque.S_bm_block_start))
	if BlockErr != nil {
		fmt.Println("ERROR de MKKFS: ", BlockErr)
		return
	}

	/*Crear inodo lleno de -1*/
	var NuevoInodo Structs.Inode
	for i := 0; i < 15; i++ {
		NuevoInodo.I_block[i] = -1
	}

	/*Crear todos los inodos del sistema de archivos*/
	for i := int32(0); i < n; i++ {
		err := Tools.WriteObject(disk, NuevoInodo, int64(NuevoSuperBloque.S_inode_start+i*int32(binary.Size(Structs.Inode{}))))
		if err != nil {
			fmt.Println("ERROR de MKFS: ", err)
			return
		}
	}

	/*Creacion de todos los bloques de carpetas que puede crear*/
	BlocksFile := make([]Structs.FileBlock, 3*n)
	BlocksFileErr := Tools.WriteObject(disk, BlocksFile, int64(NuevoSuperBloque.S_bm_block_start))
	if BlocksFileErr != nil {
		fmt.Println("ERROR de MKFS: ", BlocksFileErr)
		return
	}

	/*Creacion del Inodo 0*/
	var InodoCero Structs.Inode
	InodoCero.I_uid = 1
	InodoCero.I_gid = 1
	InodoCero.I_size = 0 /*Como es una carpeta al inicio no tiene tamaño especiofico*/
	copy(InodoCero.I_atime[:], date)
	copy(InodoCero.I_ctime[:], date)
	copy(InodoCero.I_mtime[:], date)
	copy(InodoCero.I_type[:], "0") //Como es raiz es de tipo carpeta
	copy(InodoCero.I_perm[:], "664")

	for i := int32(0); i < 15; i++ {
		InodoCero.I_block[i] = -1
	}

	InodoCero.I_block[0] = 0 /*Apuntador al bloque 0*/

	/**Crear el folder*/
	var folderBlock0 Structs.FolderBlock /*-*-*-*-*-*-**-*/
	folderBlock0.B_content[0].B_inodo = 0
	copy(folderBlock0.B_content[0].B_name[:], ".")
	folderBlock0.B_content[1].B_inodo = 0
	copy(folderBlock0.B_content[1].B_name[:], "..")
	folderBlock0.B_content[2].B_inodo = 1
	copy(folderBlock0.B_content[2].B_name[:], "users.txt")
	folderBlock0.B_content[3].B_inodo = -1

	/*El inodo 1 es el que contendra el archivo*/
	var InodoUno Structs.Inode
	InodoUno.I_uid = 1
	InodoUno.I_gid = 1
	InodoUno.I_size = int32(binary.Size(Structs.FolderBlock{}))
	copy(InodoUno.I_atime[:], date)
	copy(InodoUno.I_ctime[:], date)
	copy(InodoUno.I_mtime[:], date)
	copy(InodoUno.I_type[:], "1") //es del archivo
	copy(InodoCero.I_perm[:], "664")
	for i := int32(0); i < 15; i++ {
		InodoUno.I_block[i] = -1
	}

	/*El InodoUNo apunta al Bloque1*/
	InodoUno.I_block[0] = 1
	datos := "1,G,root\n1,U,root,root,123\n"
	var Block1File Structs.FileBlock
	copy(Block1File.B_content[:], []byte(datos))
	fmt.Println("MKFS INFO: SE creó users.txt con los datos : \n", datos)

	/*Escribir el superBloque*/
	Tools.WriteObject(disk, NuevoSuperBloque, int64(particion.Start))

	/*Ingresar el bitmap de Inodos*/
	Tools.WriteObject(disk, byte(1), int64(NuevoSuperBloque.S_bm_inode_start))
	Tools.WriteObject(disk, byte(1), int64(NuevoSuperBloque.S_bm_inode_start+1))

	/*Ingresar el bitmap de bloques*/
	Tools.WriteObject(disk, byte(1), int64(NuevoSuperBloque.S_bm_block_start+1))
	Tools.WriteObject(disk, byte(1), int64(NuevoSuperBloque.S_bm_block_start))

	/*Ingresar InodoCero*/
	Tools.WriteObject(disk, InodoCero, int64(NuevoSuperBloque.S_inode_start))
	/*Ingresar InodoUno*/
	Tools.WriteObject(disk, InodoUno, int64(NuevoSuperBloque.S_inode_start+int32(binary.Size(Structs.Inode{}))))

	/*Ingresar el BloqueCero*/
	Tools.WriteObject(disk, folderBlock0, int64(NuevoSuperBloque.S_block_start))
	/*Ingresar el Bloque Uno*/
	Tools.WriteObject(disk, Block1File, int64(NuevoSuperBloque.S_block_start+int32(binary.Size(Structs.FileBlock{}))))

}
