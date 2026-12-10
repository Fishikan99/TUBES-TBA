int cek_batas(int nilai, int batas) {
    int status = 0;
    if (nilai >= batas) {
        status = 1;
    } else {
        status = 0;
    }
    return status;
}

int main() {
    int x = 10;
    int y = 4;
    int total = 0;

    while (x > 0) {
        if (x != y) {
            total = total + (x * 2);
        } else {
            total = total + y;
        }
        x = x - 2;
    }

    if (total >= 10) {
        return 1;
    }
    return 0;
}