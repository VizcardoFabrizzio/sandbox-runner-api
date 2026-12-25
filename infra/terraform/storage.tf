resource "libvirt_pool" "sandbox" {
  name = var.pool_name
  type = "dir"

  target = {
    path = var.pool_path
  }
}

resource "libvirt_volume" "base" {
  name = "debian-13-genericcloud-amd64.qcow2"
  pool = libvirt_pool.sandbox.name

  target = {
    format = {
      type = "qcow2"
    }
  }

  create = {
    content = {
      url = var.base_image_url
    }
  }
}

resource "libvirt_volume" "disk" {
  name     = "${var.vm_name}.qcow2"
  pool     = libvirt_pool.sandbox.name
  capacity = var.vm_disk_gb * 1024 * 1024 * 1024

  target = {
    format = {
      type = "qcow2"
    }
  }

  backing_store = {
    path = libvirt_volume.base.path
    format = {
      type = "qcow2"
    }
  }
}
