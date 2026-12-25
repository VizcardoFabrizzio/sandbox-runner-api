resource "libvirt_network" "sandbox" {
  name      = var.network_name
  autostart = true

  forward = {
    mode = "nat"
  }

  domain = {
    name = "sandbox.local"
  }

  ips = [
    {
      family  = "ipv4"
      address = var.network_gateway
      prefix  = 24
      dhcp = {
        ranges = [
          {
            start = var.network_dhcp_start
            end   = var.network_dhcp_end
          }
        ]
        hosts = [
          {
            mac  = var.vm_mac
            ip   = var.vm_ip
            name = var.vm_name
          }
        ]
      }
    }
  ]
}
