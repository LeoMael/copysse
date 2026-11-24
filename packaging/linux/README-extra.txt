
Linux
-----
Necesita WebKitGTK 4.1 y GTK 3 del sistema:
  Debian/Ubuntu:  sudo apt install libwebkit2gtk-4.1-0 libgtk-3-0
  Fedora:         sudo dnf install webkit2gtk4.1 gtk3
  openSUSE:       sudo zypper install libwebkit2gtk-4_1-0 libgtk-3-0

Para que aparezca en el menú de aplicaciones (opcional, solo tu usuario):
  ./install-menu.sh
  (copia copysse.desktop y el icono a ~/.local/share, apuntando a esta carpeta)

Ayuda de la CLI: ./copysse --help
