# Heart para Android (APK)

Un solo APK: lleva el servidor de Heart (Go) y la interfaz embebidas. Todos los datos
(base SQLite, configuración, logs) se guardan en el almacenamiento privado de la app del celular.
El servidor escucha solo en 127.0.0.1 (no accesible desde la red).

Compilar: `./build-android.sh` (ver requisitos dentro del script).
