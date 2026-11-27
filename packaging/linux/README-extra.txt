
Linux
-----
Necesita WebKitGTK 4.1 y GTK 3 del sistema:
  Debian/Ubuntu:  sudo apt install libwebkit2gtk-4.1-0 libgtk-3-0
  Fedora:         sudo dnf install webkit2gtk4.1 gtk3
  openSUSE:       sudo zypper install libwebkit2gtk-4_1-0 libgtk-3-0

Para que aparezca en el menú de aplicaciones (opcional, solo tu usuario,
sin root):
  ./install-menu.sh
  (copia copysse.desktop, apuntando a esta carpeta, y los iconos de icons/
  a ~/.local/share, o a $XDG_DATA_HOME si lo tienes, y actualiza las cachés
  del menú y de los iconos. Si mueves la carpeta, vuelve a ejecutarlo.)
Para quitarlo del menú:
  ./uninstall-menu.sh

Ayuda de la CLI: ./copysse --help
