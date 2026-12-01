import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { ref, type Ref } from "vue";
import ComputeWorker from "./worker.ts?worker";

/** Worker 解析出的单个网格数据 */
interface StepMesh {
  attributes: {
    position: { array: number[] };
    normal: { array: number[] };
  };
  index: { array: number[] };
  color?: [number, number, number];
}

/** 每个容器对应一个独立的 three 实例 */
export interface ThreeViewer {
  /** 该容器独立的加载状态 */
  loading: Ref<boolean>;
  /** 销毁渲染器、动画帧、尺寸监听与几何资源 */
  destroy: () => void;
}

export function useThreejs() {
  // url -> 解析结果缓存：预览 DOM 重建时直接复用，不再重复下载与解析
  const meshCache = new Map<string, StepMesh[]>();
  // 同一 url 的并发请求去重
  const pendingTasks = new Map<string, Promise<StepMesh[]>>();

  function loadStep(url: string) {
    const cached = meshCache.get(url);
    if (cached) return Promise.resolve(cached);

    const pending = pendingTasks.get(url);
    if (pending) return pending;

    const task = (async () => {
      const response = await fetch(url);
      const buffer = await response.arrayBuffer();
      const meshes = await new Promise<StepMesh[]>((resolve, reject) => {
        const worker = new ComputeWorker();
        worker.onmessage = (e: MessageEvent) => {
          worker.terminate(); // 任务完成后终止，释放资源
          const result = e.data;
          if (!result.success || !result.meshes.length) {
            reject(new Error("STEP 解析失败：未读取到几何数据"));
            return;
          }
          resolve(result.meshes);
        };
        worker.onerror = () => {
          worker.terminate();
          reject(new Error("STEP 解析异常"));
        };
        worker.postMessage({ buffer });
      });
      meshCache.set(url, meshes);
      return meshes;
    })().finally(() => {
      pendingTasks.delete(url);
    });

    pendingTasks.set(url, task);
    return task;
  }

  function initScene(div: HTMLDivElement): ThreeViewer {
    const loading = ref(true);
    let disposed = false;
    let animationId = 0;

    const scene = new THREE.Scene();
    scene.background = new THREE.Color(0xf0f2f5);

    const camera = new THREE.PerspectiveCamera(
      45,
      (div.clientWidth || 1) / (div.clientHeight || 1),
      0.1,
      10000,
    );
    camera.position.set(10, 10, 10);

    const renderer = new THREE.WebGLRenderer({ antialias: true });
    renderer.setSize(div.clientWidth, div.clientHeight);
    renderer.setPixelRatio(window.devicePixelRatio);
    div.appendChild(renderer.domElement);

    const controls = new OrbitControls(camera, renderer.domElement);
    controls.enableDamping = true;

    // 环境光 + 两盏方向光，保证背面也有亮度
    scene.add(new THREE.AmbientLight(0xffffff, 0.6));
    const key = new THREE.DirectionalLight(0xffffff, 1.2);
    key.position.set(1, 1, 1);
    const fill = new THREE.DirectionalLight(0xffffff, 0.5);
    fill.position.set(-1, -1, -1);
    scene.add(key, fill);

    const modelGroup = new THREE.Group();
    // const worldAxes = new THREE.AxesHelper(5);
    // scene.add(worldAxes);
    scene.add(modelGroup);

    // 监听容器自身尺寸，避免全局 window resize 监听泄漏
    const resizeObserver = new ResizeObserver(() => {
      const width = div.clientWidth;
      const height = div.clientHeight;
      if (!width || !height) return;
      camera.aspect = width / height;
      camera.updateProjectionMatrix();
      renderer.setSize(width, height);
    });
    resizeObserver.observe(div);

    function animate() {
      animationId = requestAnimationFrame(animate);
      controls.update();
      renderer.render(scene, camera);
    }
    animate();

    function clearModel() {
      modelGroup.children.forEach((child) => {
        const mesh = child as THREE.Mesh;
        mesh.geometry?.dispose();
        const material = mesh.material;
        if (Array.isArray(material)) material.forEach((item) => item.dispose());
        else material?.dispose();
      });
      modelGroup.clear();
    }

    // 根据模型包围盒自动调整相机与光照距离，兼容任意单位（你的文件是英寸）
    function fitCameraToModel() {
      const box = new THREE.Box3().setFromObject(modelGroup);
      if (box.isEmpty()) return;
      const center = box.getCenter(new THREE.Vector3());
      const size = box.getSize(new THREE.Vector3());
      const maxDim = Math.max(size.x, size.y, size.z);

      camera.position.set(
        center.x + maxDim * 1.5,
        center.y + maxDim * 1.2,
        center.z + maxDim * 1.5,
      );
      camera.near = maxDim / 100;
      camera.far = maxDim * 100;
      camera.updateProjectionMatrix();
      controls.target.copy(center);
      controls.update();
    }

    function buildModel(meshes: StepMesh[]) {
      clearModel();
      for (const mesh of meshes) {
        const geometry = new THREE.BufferGeometry();
        geometry.setAttribute(
          "position",
          new THREE.Float32BufferAttribute(mesh.attributes.position.array, 3),
        );
        geometry.setAttribute(
          "normal",
          new THREE.Float32BufferAttribute(mesh.attributes.normal.array, 3),
        );
        geometry.setIndex(mesh.index.array);

        // STEP 里若带产品颜色则使用，否则给默认灰
        const color = mesh.color
          ? new THREE.Color(mesh.color[0], mesh.color[1], mesh.color[2])
          : new THREE.Color(0xb0b8c4);

        const material = new THREE.MeshStandardMaterial({
          color,
          metalness: 0.2,
          roughness: 0.6,
          side: THREE.DoubleSide,
        });
        modelGroup.add(new THREE.Mesh(geometry, material));
      }
      fitCameraToModel();
    }

    const url = div.getAttribute("path") || "";
    console.log(url);

    if (url) {
      loadStep(url)
        .then((meshes) => {
          if (disposed) return;
          buildModel(meshes);
        })
        .catch((error) => {
          // 编辑过程中每次重建都会重试，这里只打日志，避免弹窗轰炸
          console.error(error);
        })
        .finally(() => {
          if (!disposed) loading.value = false;
        });
    } else {
      loading.value = false;
    }

    const destroy = () => {
      if (disposed) return;
      disposed = true;
      cancelAnimationFrame(animationId);
      resizeObserver.disconnect();
      clearModel();
      controls.dispose();
      renderer.dispose();
      renderer.forceContextLoss();
      renderer.domElement.remove();
    };

    return { loading, destroy };
  }

  return { initScene };
}
