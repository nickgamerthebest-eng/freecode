# FreeCode v0.9.3 — modelos 3D da Empresa feitos no Blender (headless).
# Gera: boneco chibi articulado por objetos nomeados (origem nas juntas,
# pra animar por código no Three.js) + peças do prédio (mesa com PC e
# cadeira, sofá, planta, balcão da recepção, mesa de reunião, cabine do
# elevador com portas separadas, árvore e carro do entorno).
# Exporta GLB low-poly com materiais coloridos (sem textura pesada) pra
# web/models/ e salva o .blend aqui do lado pra evolução futura.
# Uso: blender -b --python criar-modelos.py
import bpy
import math
import os
from mathutils import Vector

BASE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(BASE, "..", "web", "models")
os.makedirs(OUT, exist_ok=True)

# cena limpa
bpy.ops.object.select_all(action="SELECT")
bpy.ops.object.delete()
for block in (bpy.data.meshes, bpy.data.materials, bpy.data.cameras, bpy.data.lights):
    for item in list(block):
        if item.users == 0:
            block.remove(item)

MATS = {}
def mat(name, rgb, rough=0.8):
    if name in MATS:
        return MATS[name]
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    bsdf = m.node_tree.nodes["Principled BSDF"]
    bsdf.inputs["Base Color"].default_value = (*rgb, 1.0)
    bsdf.inputs["Roughness"].default_value = rough
    MATS[name] = m
    return m

def finish(obj, material, parent=None, smooth=True):
    if material:
        obj.data.materials.append(material)
    if smooth and obj.type == "MESH":
        for poly in obj.data.polygons:
            poly.use_smooth = True
    if parent:
        obj.parent = parent
    return obj

def empty(name, loc=(0, 0, 0), parent=None):
    o = bpy.data.objects.new(name, None)
    o.location = loc
    bpy.context.collection.objects.link(o)
    if parent:
        o.parent = parent
    return o

def sphere(name, loc, scale, material, parent=None, seg=20):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=seg, ring_count=max(8, seg // 2), location=loc)
    o = bpy.context.active_object
    o.name = name
    o.scale = scale
    bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
    return finish(o, material, parent)

def box(name, loc, size, material, parent=None, rot=(0, 0, 0), bevel=0.02):
    bpy.ops.mesh.primitive_cube_add(location=loc)
    o = bpy.context.active_object
    o.name = name
    o.dimensions = size
    o.rotation_euler = rot
    bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
    if bevel:
        mod = o.modifiers.new("bevel", "BEVEL")
        mod.width = min(bevel, min(size) * 0.45)
        mod.segments = 2
        bpy.context.view_layer.objects.active = o
        bpy.ops.object.modifier_apply(modifier=mod.name)
    return finish(o, material, parent, smooth=False)

def cyl(name, loc, radius, depth, material, parent=None, rot=(0, 0, 0), verts=16, r2=None):
    if r2 is None:
        bpy.ops.mesh.primitive_cylinder_add(vertices=verts, radius=radius, depth=depth, location=loc)
    else:
        bpy.ops.mesh.primitive_cone_add(vertices=verts, radius1=radius, radius2=r2, depth=depth, location=loc)
    o = bpy.context.active_object
    o.name = name
    o.rotation_euler = rot
    return finish(o, material, parent)

# cores (materiais nomeados: o app recolore camisa/pele/calca/carro)
PELE = mat("pele", (1.0, 0.85, 0.70), 0.65)
CAMISA = mat("camisa", (0.23, 0.51, 0.96), 0.85)
CALCA = mat("calca", (0.21, 0.31, 0.48), 0.85)
SAPATO = mat("sapato", (0.95, 0.95, 0.95), 0.5)
MADEIRA = mat("madeira", (0.63, 0.42, 0.28), 0.8)
MADEIRA_CLARA = mat("madeira-clara", (1.0, 0.93, 0.82), 0.8)
TEAL = mat("teal", (0.16, 0.62, 0.56), 0.85)
NAVY = mat("navy", (0.11, 0.21, 0.34), 0.6)
TELA = mat("tela", (0.06, 0.16, 0.24), 0.35)
VERDE = mat("verde", (0.18, 0.49, 0.20), 0.9)
VERDE_CLARO = mat("verde-claro", (0.40, 0.73, 0.42), 0.9)
TRONCO = mat("tronco", (0.43, 0.30, 0.25), 0.9)
TERRACOTA = mat("terracota", (0.71, 0.40, 0.30), 0.85)
VIDRO = mat("vidro", (0.56, 0.79, 0.90), 0.2)
CARRO = mat("carro", (0.90, 0.22, 0.27), 0.35)
PRETO = mat("preto", (0.08, 0.08, 0.08), 0.6)
BRANCO = mat("branco", (1, 1, 1), 0.6)
CREME = mat("creme", (0.96, 0.89, 0.77), 0.85)
ACO = mat("aco", (0.55, 0.65, 0.72), 0.4)

# ============================================================ boneco
# Frente do boneco = -Y no Blender (vira +Z no glTF/Three).
boneco = empty("Boneco")
for side, sx in (("L", -1), ("R", 1)):
    hip = empty(f"Leg{side}", (sx * 0.17, 0, 0.56), boneco)
    cyl(f"Coxa{side}", (0, 0, -0.16), 0.115, 0.34, CALCA, hip)
    knee = empty(f"Shin{side}", (0, 0, -0.32), hip)
    cyl(f"Canela{side}", (0, 0, -0.14), 0.09, 0.30, PELE, knee)
    sphere(f"Sapato{side}", (0, -0.07, -0.30), (0.13, 0.20, 0.07), SAPATO, knee)
    box(f"Sola{side}", (0, -0.08, -0.345), (0.20, 0.34, 0.045), NAVY, knee, bevel=0.015)
torso = empty("Torso", (0, 0, 0.56), boneco)
sphere("Corpo", (0, 0, 0.30), (0.42, 0.36, 0.43), CAMISA, torso, seg=24)
sphere("Barriga", (0, -0.13, 0.14), (0.30, 0.24, 0.26), CAMISA, torso)
for side, sx in (("L", -1), ("R", 1)):
    sh = empty(f"Arm{side}", (sx * 0.40, 0, 0.52), torso)
    sphere(f"Ombro{side}", (0, 0, 0), (0.15, 0.15, 0.15), CAMISA, sh)
    cyl(f"Bracinho{side}", (sx * 0.04, 0, -0.17), 0.095, 0.34, CAMISA, sh)
    el = empty(f"Fore{side}", (sx * 0.07, 0, -0.34), sh)
    cyl(f"Antebraco{side}", (0, 0, -0.14), 0.08, 0.30, PELE, el)
    sphere(f"Maozinha{side}", (0, -0.01, -0.32), (0.105, 0.105, 0.115), PELE, el)
head = empty("Head", (0, 0, 1.38), boneco)
sphere("Cabeca", (0, 0, 0), (0.46, 0.42, 0.43), PELE, head, seg=28)
for sx in (-1, 1):
    sphere("Orelha", (sx * 0.45, 0, -0.02), (0.05, 0.09, 0.11), PELE, head)
sphere("Nariz", (0, -0.43, -0.08), (0.055, 0.04, 0.045), PELE, head)

# ============================================================ peças do prédio
# Mesa com PC + cadeira (cadeira atrás = +Y no Blender)
desk = empty("Desk")
box("Tampo", (0, 0, 0.80), (1.9, 0.95, 0.13), MADEIRA_CLARA, desk)
for lx in (-0.82, 0.82):
    box("PeMesa", (lx, 0, 0.39), (0.12, 0.78, 0.78), MADEIRA, desk)
mon = empty("Monitor", (0.42, -0.22, 0.87), desk)
box("Moldura", (0, 0, 0.38), (0.95, 0.06, 0.62), NAVY, mon)
box("Tela", (0, 0.045, 0.38), (0.84, 0.02, 0.50), TELA, mon, bevel=0.005)
box("Suporte", (0, 0.04, 0.02), (0.12, 0.12, 0.28), NAVY, mon)
box("Teclado", (-0.18, -0.24, 0.90), (0.78, 0.30, 0.05), NAVY, desk)
sphere("Mouse", (0.34, -0.28, 0.91), (0.09, 0.12, 0.05), TEAL, desk)
cyl("Caneca", (-0.72, 0.18, 0.96), 0.09, 0.18, TERRACOTA, desk)
chair = empty("Cadeira", (-0.12, 0.82, 0), desk)
box("Assento", (0, 0, 0.56), (0.72, 0.68, 0.16), TEAL, chair, bevel=0.05)
box("Encosto", (0, 0.34, 1.02), (0.72, 0.16, 0.82), TEAL, chair, bevel=0.05)
cyl("PeCadeira", (0, 0, 0.28), 0.05, 0.5, NAVY, chair)
cyl("BaseCadeira", (0, 0, 0.07), 0.34, 0.06, NAVY, chair)

sofa = empty("Sofa")
box("SofaBase", (0, 0, 0.42), (2.2, 0.9, 0.42), TEAL, sofa, bevel=0.08)
box("SofaEncosto", (0, 0.36, 0.85), (2.2, 0.24, 0.85), TEAL, sofa, bevel=0.08)
for sx in (-1.05, 1.05):
    box("SofaBraco", (sx, 0, 0.68), (0.28, 0.9, 0.62), TEAL, sofa, bevel=0.08)
for cx in (-0.52, 0.52):
    box("Almofada", (cx, -0.04, 0.68), (0.92, 0.72, 0.18), mat("almofada", (0.98, 0.80, 0.45)), sofa, bevel=0.06)

plant = empty("Plant")
cyl("Vaso", (0, 0, 0.25), 0.30, 0.5, TERRACOTA, plant, r2=0.24)
for i in range(5):
    a = i / 5 * math.pi * 2
    leaf = cyl("Folha", (math.sin(a) * 0.2, math.cos(a) * 0.2, 0.9), 0.20, 0.95,
               VERDE if i % 2 else VERDE_CLARO, plant, verts=8, r2=0.02)
    leaf.rotation_euler = (math.cos(a) * 0.38, math.sin(a) * 0.38, 0)

counter = empty("Counter")
box("Balcao", (0, 0, 0.53), (4.6, 0.95, 1.05), MADEIRA, counter, bevel=0.04)
box("BalcaoTopo", (0, 0, 1.12), (4.9, 1.15, 0.14), MADEIRA_CLARA, counter, bevel=0.03)
box("BalcaoFaixa", (0, -0.49, 0.58), (4.6, 0.04, 0.5), TEAL, counter, bevel=0.01)

meeting = empty("MeetingTable")
box("MesaReuniao", (0, 0, 0.82), (5.6, 1.9, 0.16), MADEIRA_CLARA, meeting, bevel=0.04)
for lx in (-2.4, 2.4):
    box("PeReuniao", (lx, 0, 0.4), (0.18, 1.5, 0.8), MADEIRA, meeting)

cabin = empty("Cabin")
box("CabinePiso", (0, 0, 0.07), (1.55, 1.55, 0.14), ACO, cabin)
box("CabineTeto", (0, 0, 2.62), (1.55, 1.55, 0.14), NAVY, cabin)
box("CabineFundo", (0, 0.74, 1.34), (1.55, 0.09, 2.55), CREME, cabin)
for sx in (-0.74, 0.74):
    box("CabineLado", (sx, 0, 1.34), (0.07, 1.5, 2.55), VIDRO, cabin, bevel=0.01)
porta_l = box("PortaL", (-0.38, -0.76, 1.30), (0.74, 0.07, 2.45), ACO, cabin, bevel=0.01)
porta_r = box("PortaR", (0.38, -0.76, 1.30), (0.74, 0.07, 2.45), ACO, cabin, bevel=0.01)
box("CabineLuz", (0, 0, 2.5), (0.7, 0.7, 0.05), mat("luz", (1.0, 0.85, 0.4)), cabin, bevel=0.01)

tree = empty("Tree")
cyl("Tronco", (0, 0, 0.75), 0.20, 1.5, TRONCO, tree, r2=0.15)
sphere("Copa", (0, 0, 2.1), (1.05, 1.05, 1.05), VERDE, tree)
sphere("Copa2", (0.65, -0.25, 1.65), (0.75, 0.75, 0.75), VERDE_CLARO, tree)
sphere("Copa3", (-0.6, 0.2, 1.8), (0.65, 0.65, 0.65), VERDE_CLARO, tree)

car = empty("Car")
box("Carroceria", (0, 0, 0.45), (2.5, 1.15, 0.55), CARRO, car, bevel=0.12)
box("CabineCarro", (-0.1, 0, 0.95), (1.35, 1.05, 0.5), VIDRO, car, bevel=0.1)
box("TetoCarro", (-0.1, 0, 1.23), (1.45, 1.1, 0.09), CARRO, car, bevel=0.04)
for wx, wy in ((-0.85, 0.58), (0.85, 0.58), (-0.85, -0.58), (0.85, -0.58)):
    cyl("Roda", (wx, wy, 0.30), 0.30, 0.16, PRETO, car, rot=(math.pi / 2, 0, 0))
    cyl("Calota", (wx, wy * 1.02, 0.30), 0.14, 0.17, BRANCO, car, rot=(math.pi / 2, 0, 0))
box("Farol", (1.27, 0, 0.5), (0.08, 0.8, 0.16), mat("farol", (1.0, 0.9, 0.6)), car, bevel=0.02)

# prédio-modelo (referência completa no .blend; no app os andares são
# dinâmicos e usam as peças acima + casca por código colorida)
predio = empty("PredioModelo")
for f in range(3):
    z = f * 3.55
    box("Laje", (0, 0, z - 0.14), (18.7, 7.1, 0.28), TERRACOTA, predio)
    box("ParedeFundo", (0, 3.84, z + 1.78), (18, 0.28, 3.55), CREME, predio)
    for sx in (-9.14, 9.14):
        box("ParedeLado", (sx, 0.35, z + 1.78), (0.28, 6.7, 3.55), mat("parede-lado", (0.93, 0.83, 0.67)), predio)
box("Telhado", (0, 0, 3 * 3.55 + 0.05), (18.9, 8.3, 0.42), mat("telhado", (0.63, 0.29, 0.24)), predio)

def export_glb(roots, filename):
    bpy.ops.object.select_all(action="DESELECT")
    for root in roots:
        root.select_set(True)
        for child in root.children_recursive:
            child.select_set(True)
    bpy.context.view_layer.objects.active = roots[0]
    path = os.path.join(OUT, filename)
    bpy.ops.export_scene.gltf(filepath=path, export_format="GLB",
                              use_selection=True, export_apply=True,
                              export_yup=True)
    print("GLB:", path, os.path.getsize(path), "bytes")

export_glb([boneco], "boneco.glb")
export_glb([desk, sofa, plant, counter, meeting, cabin, tree, car], "predio-pecas.glb")

blend_path = os.path.join(BASE, "predio-e-bonecos.blend")
bpy.ops.wm.save_as_mainfile(filepath=blend_path)
print("BLEND:", blend_path, os.path.getsize(blend_path), "bytes")
print("OBJETOS:", len(bpy.data.objects))
