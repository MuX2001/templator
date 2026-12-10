-- The exported Markdown lives one directory below the source and its assets.
function Image(image)
  local src = image.src
  if src:match("^%a[%w+.-]*:") or src:match("^[/#]") then
    return image
  end
  image.src = "../" .. src
  return image
end
