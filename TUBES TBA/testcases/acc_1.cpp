int hitung_pangkat(int basis, int eksponen) {
    int hasil = 1;
    while (eksponen > 0) {
        hasil = hasil * basis;
        eksponen = eksponen - 1;
    }
    return hasil;
}

int main() {
    int angka = 3;
    int batas = 2;
    int skor = 0;

    if (angka != batas) {
        skor = (angka + batas) * 4;
    } else {
        skor = angka / 2;
    }

    return skor;
}