import { formatSize } from "./format";

describe("formatSize", () => {
  it("bytes y KB sin decimales; MB y GB con uno", () => {
    expect(formatSize(0)).toBe("0 B");
    expect(formatSize(512)).toBe("512 B");
    expect(formatSize(33_000)).toBe("33 KB");
    expect(formatSize(830_000)).toBe("830 KB");
    expect(formatSize(96_400)).toBe("96 KB");
    expect(formatSize(4_576_000)).toBe("4.6 MB");
    expect(formatSize(1_200_000_000)).toBe("1.2 GB");
  });

  it("al redondear a 1000 pasa a la unidad siguiente", () => {
    expect(formatSize(999)).toBe("999 B");
    expect(formatSize(999_700)).toBe("1.0 MB");
    expect(formatSize(999_960_000)).toBe("1.0 GB");
  });
});
