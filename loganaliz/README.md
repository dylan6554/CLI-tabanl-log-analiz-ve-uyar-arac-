dockerla çalıştırmak için :
docker build -t loganaliz .
Kullanım log dosyası analizi ise :  docker run 1 <logdosyasıyolu> \n anlık izleme ise : docker run loganaliz 2 <logdosyasıyolu> <kuraldosyası> <csvdosyası>
