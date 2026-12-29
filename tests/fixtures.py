"""Creates the files that e2e.py expects. Usage: fixtures.py <empty folder>"""
import os
import shutil
import sys
import zipfile

ROOT = sys.argv[1]
ICON = os.path.join(os.path.dirname(os.path.abspath(__file__)), "../server/web/icon-512.png")


def write(name, text):
    path = os.path.join(ROOT, name)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)


for d in ("Dokumentumok/Közös", "Dokumentumok/Titkos", "Képek", "Zene"):
    write(d + "/f.txt", d + "\n")
os.symlink("../Dokumentumok/Titkos", os.path.join(ROOT, "Zene/titkos"))
write("olvass.md", "# Teszt\n")
write("a.html", "<html><head></head><body>x</body></html>\n")
write("xss.html", "<script>window.name = 'xss'</script><img src=x onerror=\"window.name='xss'\">")
write("xss.svg", "<svg xmlns='http://www.w3.org/2000/svg' onload=\"window.name='xss'\"><script>window.name='xss'</script></svg>")
write("teszt.pdf", "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj 2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj "
      "3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj\ntrailer<</Root 1 0 R>>\n")
shutil.copy(ICON, os.path.join(ROOT, "Képek/kép.png"))
shutil.copy(ICON, os.path.join(ROOT, "ikon.png"))
with zipfile.ZipFile(os.path.join(ROOT, "könyv.epub"), "w") as z:
    z.writestr("mimetype", "application/epub+zip")
    z.writestr("META-INF/container.xml", "<?xml version='1.0'?><container version='1.0' xmlns='urn:oasis:names:tc:opendocument:xmlns:container'>"
               "<rootfiles><rootfile full-path='c.opf' media-type='application/oebps-package+xml'/></rootfiles></container>")
    z.writestr("c.opf", "<?xml version='1.0'?><package xmlns='http://www.idpf.org/2007/opf' version='2.0' unique-identifier='i'><metadata "
               "xmlns:dc='http://purl.org/dc/elements/1.1/'><dc:title>K</dc:title><dc:identifier id='i'>1</dc:identifier><dc:language>hu</dc:language></metadata>"
               "<manifest><item id='a' href='a.xhtml' media-type='application/xhtml+xml'/><item id='n' href='t.ncx' media-type='application/x-dtbncx+xml'/></manifest>"
               "<spine toc='n'><itemref idref='a'/></spine></package>")
    z.writestr("t.ncx", "<?xml version='1.0'?><ncx xmlns='http://www.daisy.org/z3986/2005/ncx/' version='2005-1'><head/><docTitle><text>K</text></docTitle>"
               "<navMap><navPoint id='a' playOrder='1'><navLabel><text>1</text></navLabel><content src='a.xhtml'/></navPoint></navMap></ncx>")
    z.writestr("a.xhtml", "<html xmlns='http://www.w3.org/1999/xhtml'><head><title>1</title></head><body><p>Könyv</p></body></html>")
