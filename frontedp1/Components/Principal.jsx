import React, { useState } from 'react';
import "../Styles/Principal.css"

export default function Comandos({newIP="localhost"}) {
    const [textValue, setTextValue] = useState('');
    const [textExit, setTextExit] = useState('');

    const handleTextChange = (event) => {
        setTextValue(event.target.value);
    };

    /*Limpiar la consola*/
    const handlerClean = () => {
        setTextValue("");
        setTextExit("");
    }

    const sendData = async (e) => {
        e.preventDefault();
        const data = {
            text: textValue
        };

        try {
            const response = await fetch(`http://localhost:8080/analizar`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(data)
            });

            if (!response.ok) {
                throw new Error('Nose pudieron enviar los datos');
            }

            const responseData = await response.json();
            console.log('Respuesta del servidor:', responseData);
            console.log('Respuesta del metodo:', responseData.message)
            setTextExit(responseData.message)
        } catch (error) {
            console.error('ERROR:', error);
        }
    }

    const handleLoadClick = () => {
        const input = document.createElement("input");
        input.type = "file";
        input.addEventListener("change",handleFileChange);
        input.click();
    }

    const handleFileChange = (e) => {
        const file = e.target.files[0];
        const reader = new FileReader();
        reader.onload = (e) => {
            const text = e.target.result;
            setTextValue(text);
        }
        reader.readAsText(file);
    }

    return(
        <div className='contenedorEjecutar'>
            <div id="espacio">&nbsp;&nbsp;&nbsp;</div>
            <table>
                <tbody>
                <p className='h2'>--     Sistema de Creacion de Discos Binarios     --</p>
                <tr><td><p className='h1'><strong>ENTRADA</strong></p></td></tr>

                    <tr>
                        <td>
                            <textarea
                                className='entrada'
                                value={textValue}
                                onChange={handleTextChange}
                                placeholder='INGRESE LOS COMANDOS A EJECUTAR'
                                id='inputComands'
                            />
                        </td>
                    </tr>

                    <tr><td><strong><p className='h1'><strong>SALIDA</strong></p></strong></td></tr>

                    <tr>
                        <td>
                            <textarea
                                className='salida'
                                value={textExit}
                                id='inputComands'
                                readOnly
                            />
                        </td>
                    </tr>

                    <tr>
                        <td style={{textAlign:'center'}}>
                            <div className="botones">
                                <button type="button" className="button" onClick={(e) => sendData(e)}>Ejecutar</button>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;
                                <button type="button" className="button" onClick={(e) => handlerClean(e)}>Limpiar Campos</button>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;
                                <button type="button" className="button" onClick={(e) => handleLoadClick(e)}>Cargar archivo</button>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;
                            </div> 
                        </td>
                    </tr>              
                </tbody>
            </table>           
        </div>
    );
}